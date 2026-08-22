package scheduler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"strings"
	"time"
)

var (
	ErrNotFound  = errors.New("scheduled job not found")
	ErrOwnership = errors.New("scheduled job ownership lost")
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}
type Job struct {
	ID, Kind, Payload, Status, Owner, ClaimToken, LastError string
	Attempts, MaxAttempts                                   int
	RunAt, LockedUntil, CompletedAt                         time.Time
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
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS scheduled_jobs(id TEXT PRIMARY KEY,kind TEXT NOT NULL,payload TEXT NOT NULL,status TEXT NOT NULL,owner TEXT NOT NULL,claim_token TEXT NOT NULL DEFAULT '',attempts INTEGER NOT NULL,max_attempts INTEGER NOT NULL,run_at TEXT NOT NULL,locked_until TEXT NOT NULL,last_error TEXT NOT NULL,completed_at TEXT NOT NULL);CREATE INDEX IF NOT EXISTS idx_scheduled_due ON scheduled_jobs(status,run_at,locked_until)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	if err = ensureSchedulerColumn(db, "claim_token", `ALTER TABLE scheduled_jobs ADD COLUMN claim_token TEXT NOT NULL DEFAULT ''`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Schedule(ctx context.Context, job Job) error {
	job.ID = strings.TrimSpace(job.ID)
	job.Kind = strings.TrimSpace(job.Kind)
	if job.ID == "" || job.Kind == "" || job.MaxAttempts < 1 {
		return fmt.Errorf("invalid scheduled job")
	}
	runAt := job.RunAt.UTC()
	if runAt.IsZero() {
		runAt = s.now().UTC()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO scheduled_jobs(id,kind,payload,status,owner,attempts,max_attempts,run_at,locked_until,last_error,completed_at)VALUES(?,?,?,'pending','',0,?,?,'','','')`, job.ID, job.Kind, job.Payload, job.MaxAttempts, formatScheduleTime(runAt))
	return err
}
func (s *Store) Reserve(ctx context.Context, owner string, limit int, lockFor time.Duration) ([]Job, error) {
	if owner == "" || limit < 1 || lockFor <= 0 {
		return nil, fmt.Errorf("invalid reservation")
	}
	now := s.now().UTC()
	until := now.Add(lockFor)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id FROM scheduled_jobs WHERE attempts<max_attempts AND run_at<=? AND (status='pending' OR (status='running' AND locked_until<=?)) ORDER BY run_at,id LIMIT ?`, formatScheduleTime(now), formatScheduleTime(now), limit)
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
	jobs := []Job{}
	for _, id := range ids {
		token, err := newSchedulerToken()
		if err != nil {
			return nil, err
		}
		result, err := tx.ExecContext(ctx, `UPDATE scheduled_jobs SET status='running',owner=?,claim_token=?,attempts=attempts+1,locked_until=? WHERE id=? AND (status='pending' OR locked_until<=?)`, owner, token, formatScheduleTime(until), id, formatScheduleTime(now))
		if err != nil {
			return nil, err
		}
		changed, _ := result.RowsAffected()
		if changed != 1 {
			continue
		}
		job, err := scanJob(tx.QueryRowContext(ctx, `SELECT id,kind,payload,status,owner,claim_token,attempts,max_attempts,run_at,locked_until,last_error,completed_at FROM scheduled_jobs WHERE id=?`, id))
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return jobs, nil
}
func (s *Store) Complete(ctx context.Context, id, owner, token string) error {
	return s.finish(ctx, id, owner, token, "complete", "", time.Time{})
}
func (s *Store) Fail(ctx context.Context, id, owner, token string, cause error, retryAt time.Time) error {
	status := "pending"
	var attempts, max int
	if err := s.db.QueryRowContext(ctx, `SELECT attempts,max_attempts FROM scheduled_jobs WHERE id=? AND owner=? AND claim_token=? AND status='running'`, id, owner, token).Scan(&attempts, &max); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOwnership
		}
		return err
	}
	if attempts >= max {
		status = "failed"
	}
	return s.finish(ctx, id, owner, token, status, cause.Error(), retryAt)
}
func (s *Store) finish(ctx context.Context, id, owner, token, status, lastError string, retryAt time.Time) error {
	completed := ""
	runAt := retryAt.UTC()
	if status == "complete" {
		completed = formatScheduleTime(s.now().UTC())
	}
	if runAt.IsZero() {
		runAt = s.now().UTC()
	}
	result, err := s.db.ExecContext(ctx, `UPDATE scheduled_jobs SET status=?,owner='',claim_token='',locked_until='',last_error=?,run_at=?,completed_at=? WHERE id=? AND owner=? AND claim_token=? AND status='running'`, status, lastError, formatScheduleTime(runAt), completed, id, owner, token)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return ErrOwnership
	}
	return nil
}
func (s *Store) Get(ctx context.Context, id string) (Job, error) {
	job, err := scanJob(s.db.QueryRowContext(ctx, `SELECT id,kind,payload,status,owner,claim_token,attempts,max_attempts,run_at,locked_until,last_error,completed_at FROM scheduled_jobs WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrNotFound
	}
	return job, err
}

type rowScanner interface{ Scan(...any) error }

func scanJob(row rowScanner) (Job, error) {
	var job Job
	var runAt, locked, completed string
	if err := row.Scan(&job.ID, &job.Kind, &job.Payload, &job.Status, &job.Owner, &job.ClaimToken, &job.Attempts, &job.MaxAttempts, &runAt, &locked, &job.LastError, &completed); err != nil {
		return Job{}, err
	}
	job.RunAt, _ = time.Parse(time.RFC3339Nano, runAt)
	job.LockedUntil, _ = time.Parse(time.RFC3339Nano, locked)
	job.CompletedAt, _ = time.Parse(time.RFC3339Nano, completed)
	return job, nil
}
func formatScheduleTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }

func newSchedulerToken() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create scheduler claim token: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func ensureSchedulerColumn(db *sql.DB, name, statement string) error {
	rows, err := db.Query(`PRAGMA table_info(scheduled_jobs)`)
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
