package outbox

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"time"
)

var (
	ErrNotFound  = errors.New("outbox message not found")
	ErrClaimLost = errors.New("outbox claim lost")
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}
type Message struct {
	ID, Topic, Key, Payload, Status, Owner, ClaimToken, LastError string
	Attempts                                                      int
	AvailableAt, ClaimedUntil                                     time.Time
}

func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS outbox_messages(id TEXT PRIMARY KEY,topic TEXT NOT NULL,message_key TEXT NOT NULL,payload TEXT NOT NULL,status TEXT NOT NULL,owner TEXT NOT NULL,claim_token TEXT NOT NULL DEFAULT '',attempts INTEGER NOT NULL,available_at TEXT NOT NULL,claimed_until TEXT NOT NULL,last_error TEXT NOT NULL,UNIQUE(topic,message_key))`)
	if err != nil {
		db.Close()
		return nil, err
	}
	if err = ensureOutboxColumn(db, "claim_token", `ALTER TABLE outbox_messages ADD COLUMN claim_token TEXT NOT NULL DEFAULT ''`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Enqueue(ctx context.Context, message Message) error {
	if message.ID == "" || message.Topic == "" || message.Key == "" {
		return fmt.Errorf("outbox identity required")
	}
	now := s.now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO outbox_messages(id,topic,message_key,payload,status,owner,attempts,available_at,claimed_until,last_error)VALUES(?,?,?,?, 'pending','',0,?,'','')`, message.ID, message.Topic, message.Key, message.Payload, formatOutboxTime(now))
	return err
}
func (s *Store) Claim(ctx context.Context, owner string, limit int, lease time.Duration) ([]Message, error) {
	if owner == "" || limit < 1 || lease <= 0 {
		return nil, fmt.Errorf("invalid claim")
	}
	now := s.now().UTC()
	until := now.Add(lease)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id FROM outbox_messages WHERE (status='pending' OR (status='processing' AND claimed_until<=?)) AND available_at<=? ORDER BY available_at,id LIMIT ?`, formatOutboxTime(now), formatOutboxTime(now), limit)
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	messages := make([]Message, 0, len(ids))
	for _, id := range ids {
		token, err := newOutboxToken()
		if err != nil {
			return nil, err
		}
		result, err := tx.ExecContext(ctx, `UPDATE outbox_messages SET status='processing',owner=?,claim_token=?,attempts=attempts+1,claimed_until=? WHERE id=? AND (status='pending' OR claimed_until<=?)`, owner, token, formatOutboxTime(until), id, formatOutboxTime(now))
		if err != nil {
			return nil, err
		}
		changed, _ := result.RowsAffected()
		if changed != 1 {
			continue
		}
		message, err := scanMessage(tx.QueryRowContext(ctx, `SELECT id,topic,message_key,payload,status,owner,claim_token,attempts,available_at,claimed_until,last_error FROM outbox_messages WHERE id=?`, id))
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return messages, nil
}
func (s *Store) Acknowledge(ctx context.Context, id, owner, token string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE outbox_messages SET status='delivered',owner='',claim_token='',claimed_until='' WHERE id=? AND owner=? AND claim_token=? AND status='processing'`, id, owner, token)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrClaimLost
	}
	return nil
}
func (s *Store) Retry(ctx context.Context, id, owner, token string, cause error, delay time.Duration) error {
	available := s.now().UTC().Add(delay)
	result, err := s.db.ExecContext(ctx, `UPDATE outbox_messages SET status='pending',owner='',claim_token='',claimed_until='',available_at=?,last_error=? WHERE id=? AND owner=? AND claim_token=? AND status='processing'`, formatOutboxTime(available), cause.Error(), id, owner, token)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrClaimLost
	}
	return nil
}

type rowScanner interface{ Scan(...any) error }

func scanMessage(row rowScanner) (Message, error) {
	var message Message
	var available, claimed string
	if err := row.Scan(&message.ID, &message.Topic, &message.Key, &message.Payload, &message.Status, &message.Owner, &message.ClaimToken, &message.Attempts, &available, &claimed, &message.LastError); err != nil {
		return Message{}, err
	}
	message.AvailableAt, _ = time.Parse(time.RFC3339Nano, available)
	message.ClaimedUntil, _ = time.Parse(time.RFC3339Nano, claimed)
	return message, nil
}
func formatOutboxTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func newOutboxToken() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create outbox claim token: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func ensureOutboxColumn(db *sql.DB, name, statement string) error {
	rows, err := db.Query(`PRAGMA table_info(outbox_messages)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var column, kind string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&cid, &column, &kind, &notNull, &defaultValue, &primaryKey); err != nil {
			return err
		}
		if column == name {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(statement)
	return err
}
