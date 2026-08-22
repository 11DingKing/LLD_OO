package idempotency

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"time"
)

var (
	ErrConflict   = errors.New("idempotency key conflict")
	ErrInProgress = errors.New("request in progress")
	ErrNotFound   = errors.New("idempotency record not found")
)

type Store struct {
	db  *sql.DB
	ttl time.Duration
	now func() time.Time
}
type Record struct {
	Scope, Key, RequestHash, Status, Response string
	CreatedAt, ExpiresAt                      time.Time
}

func Open(path string, ttl time.Duration, now func() time.Time) (*Store, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("ttl must be positive")
	}
	if now == nil {
		now = time.Now
	}
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS idempotency_records(scope TEXT NOT NULL,key TEXT NOT NULL,request_hash TEXT NOT NULL,status TEXT NOT NULL,response TEXT NOT NULL,created_at TEXT NOT NULL,expires_at TEXT NOT NULL,PRIMARY KEY(scope,key))`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, ttl: ttl, now: now}, nil
}
func (s *Store) Close() error    { return s.db.Close() }
func Hash(payload []byte) string { sum := sha256.Sum256(payload); return hex.EncodeToString(sum[:]) }
func (s *Store) Begin(ctx context.Context, scope, key string, payload []byte) (Record, bool, error) {
	if scope == "" || key == "" {
		return Record{}, false, fmt.Errorf("scope and key required")
	}
	hash := Hash(payload)
	now := s.now().UTC()
	expires := now.Add(s.ttl)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, false, err
	}
	defer tx.Rollback()
	record, err := scanRecord(tx.QueryRowContext(ctx, `SELECT scope,key,request_hash,status,response,created_at,expires_at FROM idempotency_records WHERE scope=? AND key=?`, scope, key))
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(ctx, `INSERT INTO idempotency_records(scope,key,request_hash,status,response,created_at,expires_at)VALUES(?,?,?,?,?,?,?)`, scope, key, hash, "running", "", format(now), format(expires))
		if err != nil {
			return Record{}, false, err
		}
		if err = tx.Commit(); err != nil {
			return Record{}, false, err
		}
		return Record{Scope: scope, Key: key, RequestHash: hash, Status: "running", CreatedAt: now, ExpiresAt: expires}, true, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	if !record.ExpiresAt.After(now) {
		if _, err = tx.ExecContext(ctx, `UPDATE idempotency_records SET request_hash=?,status='running',response='',created_at=?,expires_at=? WHERE scope=? AND key=?`, hash, format(now), format(expires), scope, key); err != nil {
			return Record{}, false, err
		}
		if err = tx.Commit(); err != nil {
			return Record{}, false, err
		}
		return Record{Scope: scope, Key: key, RequestHash: hash, Status: "running", CreatedAt: now, ExpiresAt: expires}, true, nil
	}
	if record.RequestHash != hash {
		return Record{}, false, ErrConflict
	}
	if record.Status == "running" {
		return record, false, ErrInProgress
	}
	return record, false, tx.Commit()
}
func (s *Store) Complete(ctx context.Context, scope, key string, payload []byte, response string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE idempotency_records SET status='complete',response=? WHERE scope=? AND key=? AND request_hash=? AND status='running'`, response, scope, key, Hash(payload))
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrConflict
	}
	return nil
}
func (s *Store) ForgetExpired(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, `DELETE FROM idempotency_records WHERE expires_at<=?`, format(s.now().UTC()))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
func scanRecord(row *sql.Row) (Record, error) {
	var r Record
	var created, expires string
	err := row.Scan(&r.Scope, &r.Key, &r.RequestHash, &r.Status, &r.Response, &created, &expires)
	if err != nil {
		return Record{}, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	r.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
	return r, nil
}
func format(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }
