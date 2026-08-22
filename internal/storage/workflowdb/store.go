package workflowdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	ErrNotFound    = errors.New("workflow item not found")
	ErrConflict    = errors.New("workflow state conflict")
	ErrBusy        = errors.New("workflow resource busy")
	memorySequence atomic.Uint64
)

type Store struct{ db *sql.DB }

type Item struct {
	ID      string
	State   string
	Owner   string
	Version int64
	History []string
}

type Change struct{ ID, Expected, Next string }

func Open(path string) (*Store, error) {
	dsn := path
	if path == ":memory:" {
		dsn = fmt.Sprintf("file:workflow-%d?mode=memory&cache=shared", memorySequence.Add(1))
	} else {
		dsn += "?_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL"
	}
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open workflow database: %w", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS workflow_items(namespace TEXT NOT NULL, item_id TEXT NOT NULL, state TEXT NOT NULL, owner TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1, updated_at TEXT NOT NULL, PRIMARY KEY(namespace,item_id))`,
		`CREATE TABLE IF NOT EXISTS workflow_history(namespace TEXT NOT NULL, item_id TEXT NOT NULL, sequence INTEGER NOT NULL, event TEXT NOT NULL, recorded_at TEXT NOT NULL, PRIMARY KEY(namespace,item_id,sequence), FOREIGN KEY(namespace,item_id) REFERENCES workflow_items(namespace,item_id) ON DELETE CASCADE)`,
		`CREATE TABLE IF NOT EXISTS workflow_leases(namespace TEXT NOT NULL, resource_id TEXT NOT NULL, holder TEXT NOT NULL, acquired_at TEXT NOT NULL, PRIMARY KEY(namespace,resource_id))`,
		`CREATE TABLE IF NOT EXISTS workflow_claims(namespace TEXT NOT NULL, item_id TEXT NOT NULL, owner TEXT NOT NULL, claimed_at TEXT NOT NULL, PRIMARY KEY(namespace,item_id))`,
		`CREATE TABLE IF NOT EXISTS workflow_outcomes(namespace TEXT NOT NULL, item_id TEXT NOT NULL, status TEXT NOT NULL, error_text TEXT NOT NULL, updated_at TEXT NOT NULL, PRIMARY KEY(namespace,item_id))`,
		`CREATE TABLE IF NOT EXISTS workflow_receipts(namespace TEXT NOT NULL, item_id TEXT NOT NULL, receipt_id TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(namespace,item_id), UNIQUE(namespace,receipt_id))`,
		`CREATE INDEX IF NOT EXISTS idx_workflow_items_state ON workflow_items(namespace,state,updated_at)`,
		`CREATE INDEX IF NOT EXISTS idx_workflow_outcomes_status ON workflow_outcomes(namespace,status,updated_at)`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("workflow migration: %w", err)
		}
	}
	return nil
}

func (s *Store) withTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin workflow transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit workflow transaction: %w", err)
	}
	return nil
}

func (s *Store) Seed(ctx context.Context, namespace, id, state, owner string) error {
	if err := validateKey(namespace, id); err != nil {
		return err
	}
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO workflow_items(namespace,item_id,state,owner,version,updated_at) VALUES(?,?,?,?,1,?) ON CONFLICT(namespace,item_id) DO UPDATE SET state=excluded.state,owner=excluded.owner,version=workflow_items.version+1,updated_at=excluded.updated_at`, namespace, id, state, owner, now()); err != nil {
			return fmt.Errorf("seed item: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM workflow_history WHERE namespace=? AND item_id=?`, namespace, id); err != nil {
			return fmt.Errorf("reset history: %w", err)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO workflow_history(namespace,item_id,sequence,event,recorded_at) VALUES(?,?,1,?,?)`, namespace, id, state, now())
		return err
	})
}

func (s *Store) Get(ctx context.Context, namespace, id string) (Item, error) {
	var item Item
	err := s.db.QueryRowContext(ctx, `SELECT item_id,state,owner,version FROM workflow_items WHERE namespace=? AND item_id=?`, namespace, id).Scan(&item.ID, &item.State, &item.Owner, &item.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("get item: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT event FROM workflow_history WHERE namespace=? AND item_id=? ORDER BY sequence`, namespace, id)
	if err != nil {
		return Item{}, fmt.Errorf("get history: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var event string
		if err := rows.Scan(&event); err != nil {
			return Item{}, err
		}
		item.History = append(item.History, event)
	}
	return item, rows.Err()
}

func (s *Store) Transition(ctx context.Context, namespace, id, expected, next string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error { return transition(ctx, tx, namespace, id, expected, next) })
}

func transition(ctx context.Context, tx *sql.Tx, namespace, id, expected, next string) error {
	result, err := tx.ExecContext(ctx, `UPDATE workflow_items SET state=?,version=version+1,updated_at=? WHERE namespace=? AND item_id=? AND state=?`, next, now(), namespace, id, expected)
	if err != nil {
		return fmt.Errorf("transition item: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return ErrConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_history(namespace,item_id,sequence,event,recorded_at) SELECT namespace,item_id,COALESCE(MAX(sequence),0)+1,?,? FROM workflow_history WHERE namespace=? AND item_id=?`, next, now(), namespace, id)
	return err
}

func (s *Store) ApplyBatch(ctx context.Context, namespace string, changes []Change) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		for _, change := range changes {
			var state string
			if err := tx.QueryRowContext(ctx, `SELECT state FROM workflow_items WHERE namespace=? AND item_id=?`, namespace, change.ID).Scan(&state); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrNotFound
				}
				return err
			}
			if state != change.Expected {
				return ErrConflict
			}
		}
		for _, change := range changes {
			if err := transition(ctx, tx, namespace, change.ID, change.Expected, change.Next); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) ApplyOne(ctx context.Context, namespace string, change Change) error {
	return s.Transition(ctx, namespace, change.ID, change.Expected, change.Next)
}

func (s *Store) AcquireLease(ctx context.Context, namespace, resource, holder string) (func(), error) {
	_, err := s.db.ExecContext(ctx, `INSERT INTO workflow_leases(namespace,resource_id,holder,acquired_at) VALUES(?,?,?,?)`, namespace, resource, holder, now())
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrBusy
		}
		return nil, fmt.Errorf("acquire lease: %w", err)
	}
	var once atomic.Bool
	release := func() {
		if once.CompareAndSwap(false, true) {
			_, _ = s.db.Exec(`DELETE FROM workflow_leases WHERE namespace=? AND resource_id=? AND holder=?`, namespace, resource, holder)
		}
	}
	return release, nil
}

func (s *Store) LeaseCount(ctx context.Context, namespace string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_leases WHERE namespace=?`, namespace).Scan(&count)
	return count, err
}

func (s *Store) Claim(ctx context.Context, namespace, id, owner string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO workflow_claims(namespace,item_id,owner,claimed_at) VALUES(?,?,?,?)`, namespace, id, owner, now())
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ErrConflict
		}
		return fmt.Errorf("claim item: %w", err)
	}
	return nil
}

func (s *Store) Owner(ctx context.Context, namespace, id string) (string, error) {
	var owner string
	err := s.db.QueryRowContext(ctx, `SELECT owner FROM workflow_claims WHERE namespace=? AND item_id=?`, namespace, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return owner, err
}

func (s *Store) SetOwner(ctx context.Context, namespace, id, owner string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO workflow_claims(namespace,item_id,owner,claimed_at) VALUES(?,?,?,?) ON CONFLICT(namespace,item_id) DO UPDATE SET owner=excluded.owner,claimed_at=excluded.claimed_at`, namespace, id, owner, now())
	return err
}

func (s *Store) RecordFailure(ctx context.Context, namespace, id string, cause error) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO workflow_outcomes(namespace,item_id,status,error_text,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(namespace,item_id) DO UPDATE SET status=excluded.status,error_text=excluded.error_text,updated_at=excluded.updated_at`, namespace, id, "failed", cause.Error(), now())
	return err
}

func (s *Store) RecordSuccess(ctx context.Context, namespace, id string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO workflow_outcomes(namespace,item_id,status,error_text,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(namespace,item_id) DO UPDATE SET status=excluded.status,error_text='',updated_at=excluded.updated_at`, namespace, id, "delivered", "", now()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO workflow_receipts(namespace,item_id,receipt_id,created_at) VALUES(?,?,?,?) ON CONFLICT(namespace,item_id) DO NOTHING`, namespace, id, namespace+":"+id, now())
		return err
	})
}

func (s *Store) Status(ctx context.Context, namespace, id string) (string, error) {
	var status string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM workflow_outcomes WHERE namespace=? AND item_id=?`, namespace, id).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "pending", nil
	}
	return status, err
}
func (s *Store) ReceiptCount(ctx context.Context, namespace string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_receipts WHERE namespace=?`, namespace).Scan(&count)
	return count, err
}
func (s *Store) MarkCompleted(ctx context.Context, namespace, id string) error {
	return s.Seed(ctx, namespace, id, "completed", "system")
}
func (s *Store) Completed(ctx context.Context, namespace, id string) (bool, error) {
	item, err := s.Get(ctx, namespace, id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return item.State == "completed", err
}

func validateKey(namespace, id string) error {
	if strings.TrimSpace(namespace) == "" || strings.TrimSpace(id) == "" {
		return fmt.Errorf("workflow key is required")
	}
	return nil
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }
