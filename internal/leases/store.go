package leases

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
	ErrBusy       = errors.New("resource busy")
	ErrStaleToken = errors.New("stale lease token")
	ErrNotFound   = errors.New("lease not found")
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}
type Lease struct {
	Resource, Owner, Token string
	Generation             int64
	ExpiresAt              time.Time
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
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS resource_leases(resource TEXT PRIMARY KEY,owner TEXT NOT NULL,token TEXT NOT NULL UNIQUE,generation INTEGER NOT NULL,expires_at TEXT NOT NULL)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Acquire(ctx context.Context, resource, owner string, ttl time.Duration) (Lease, error) {
	if resource == "" || owner == "" || ttl <= 0 {
		return Lease{}, fmt.Errorf("invalid lease request")
	}
	now := s.now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Lease{}, err
	}
	defer tx.Rollback()
	current, err := scan(tx.QueryRowContext(ctx, `SELECT resource,owner,token,generation,expires_at FROM resource_leases WHERE resource=?`, resource))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Lease{}, err
	}
	if err == nil && current.ExpiresAt.After(now) {
		return Lease{}, ErrBusy
	}
	generation := int64(1)
	if err == nil {
		generation = current.Generation + 1
	}
	token, err := randomToken()
	if err != nil {
		return Lease{}, err
	}
	expires := now.Add(ttl)
	_, err = tx.ExecContext(ctx, `INSERT INTO resource_leases(resource,owner,token,generation,expires_at)VALUES(?,?,?,?,?) ON CONFLICT(resource)DO UPDATE SET owner=excluded.owner,token=excluded.token,generation=excluded.generation,expires_at=excluded.expires_at`, resource, owner, token, generation, formatLeaseTime(expires))
	if err != nil {
		return Lease{}, err
	}
	if err = tx.Commit(); err != nil {
		return Lease{}, err
	}
	return Lease{Resource: resource, Owner: owner, Token: token, Generation: generation, ExpiresAt: expires}, nil
}
func (s *Store) Renew(ctx context.Context, lease Lease, ttl time.Duration) (Lease, error) {
	if ttl <= 0 {
		return Lease{}, fmt.Errorf("ttl must be positive")
	}
	expires := s.now().UTC().Add(ttl)
	result, err := s.db.ExecContext(ctx, `UPDATE resource_leases SET expires_at=? WHERE resource=? AND owner=? AND token=? AND generation=?`, formatLeaseTime(expires), lease.Resource, lease.Owner, lease.Token, lease.Generation)
	if err != nil {
		return Lease{}, err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return Lease{}, ErrStaleToken
	}
	lease.ExpiresAt = expires
	return lease, nil
}
func (s *Store) Release(ctx context.Context, lease Lease) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM resource_leases WHERE resource=? AND owner=? AND token=? AND generation=?`, lease.Resource, lease.Owner, lease.Token, lease.Generation)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrStaleToken
	}
	return nil
}
func (s *Store) Get(ctx context.Context, resource string) (Lease, error) {
	lease, err := scan(s.db.QueryRowContext(ctx, `SELECT resource,owner,token,generation,expires_at FROM resource_leases WHERE resource=?`, resource))
	if errors.Is(err, sql.ErrNoRows) {
		return Lease{}, ErrNotFound
	}
	return lease, err
}

type rowScanner interface{ Scan(...any) error }

func scan(row rowScanner) (Lease, error) {
	var lease Lease
	var expires string
	if err := row.Scan(&lease.Resource, &lease.Owner, &lease.Token, &lease.Generation, &expires); err != nil {
		return Lease{}, err
	}
	lease.ExpiresAt, _ = time.Parse(time.RFC3339Nano, expires)
	return lease, nil
}
func randomToken() (string, error) {
	var bytes [18]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}
func formatLeaseTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }
