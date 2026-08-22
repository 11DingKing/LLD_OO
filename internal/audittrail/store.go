package audittrail

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"strings"
	"time"
)

var ErrInvalidEvent = errors.New("invalid audit event")

type Store struct {
	db  *sql.DB
	now func() time.Time
}
type Event struct {
	ID                                                           int64
	Actor, Action, Entity, EntityID, Outcome, RequestID, Details string
	OccurredAt                                                   time.Time
}
type Filter struct {
	Actor, Action, Entity, EntityID, Outcome, RequestID string
	AfterID                                             int64
	Limit                                               int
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
	statements := []string{`CREATE TABLE IF NOT EXISTS durable_audit_events(id INTEGER PRIMARY KEY AUTOINCREMENT,actor TEXT NOT NULL,action TEXT NOT NULL,entity TEXT NOT NULL,entity_id TEXT NOT NULL,outcome TEXT NOT NULL,request_id TEXT NOT NULL,details TEXT NOT NULL,occurred_at TEXT NOT NULL)`, `CREATE INDEX IF NOT EXISTS idx_durable_audit_entity ON durable_audit_events(entity,entity_id,id)`, `CREATE INDEX IF NOT EXISTS idx_durable_audit_request ON durable_audit_events(request_id,id)`}
	for _, statement := range statements {
		if _, err = db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Append(ctx context.Context, event Event) (Event, error) {
	event.Actor = strings.TrimSpace(event.Actor)
	event.Action = strings.TrimSpace(event.Action)
	event.Entity = strings.TrimSpace(event.Entity)
	event.EntityID = strings.TrimSpace(event.EntityID)
	event.Outcome = strings.TrimSpace(event.Outcome)
	event.RequestID = strings.TrimSpace(event.RequestID)
	if event.Actor == "" || event.Action == "" || event.Entity == "" || event.EntityID == "" || event.RequestID == "" {
		return Event{}, ErrInvalidEvent
	}
	switch event.Outcome {
	case "success", "failure", "rejected":
	default:
		return Event{}, fmt.Errorf("%w: outcome", ErrInvalidEvent)
	}
	event.OccurredAt = s.now().UTC()
	result, err := s.db.ExecContext(ctx, `INSERT INTO durable_audit_events(actor,action,entity,entity_id,outcome,request_id,details,occurred_at)VALUES(?,?,?,?,?,?,?,?)`, event.Actor, event.Action, event.Entity, event.EntityID, event.Outcome, event.RequestID, event.Details, formatAuditTime(event.OccurredAt))
	if err != nil {
		return Event{}, fmt.Errorf("append audit event: %w", err)
	}
	event.ID, err = result.LastInsertId()
	return event, err
}
func (s *Store) List(ctx context.Context, filter Filter) ([]Event, error) {
	if filter.Limit < 0 || filter.Limit > 500 {
		return nil, fmt.Errorf("limit out of range")
	}
	limit := filter.Limit
	if limit == 0 {
		limit = 100
	}
	where := []string{"id>?"}
	args := []any{filter.AfterID}
	add := func(column, value string) {
		if value = strings.TrimSpace(value); value != "" {
			where = append(where, column+"=?")
			args = append(args, value)
		}
	}
	add("actor", filter.Actor)
	add("action", filter.Action)
	add("entity", filter.Entity)
	add("entity_id", filter.EntityID)
	add("outcome", filter.Outcome)
	add("request_id", filter.RequestID)
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, `SELECT id,actor,action,entity,entity_id,outcome,request_id,details,occurred_at FROM durable_audit_events WHERE `+strings.Join(where, " AND ")+` ORDER BY id LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []Event{}
	for rows.Next() {
		var event Event
		var occurred string
		if err := rows.Scan(&event.ID, &event.Actor, &event.Action, &event.Entity, &event.EntityID, &event.Outcome, &event.RequestID, &event.Details, &occurred); err != nil {
			return nil, err
		}
		event.OccurredAt, _ = time.Parse(time.RFC3339Nano, occurred)
		events = append(events, event)
	}
	return events, rows.Err()
}
func (s *Store) CountForEntity(ctx context.Context, entity, id string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM durable_audit_events WHERE entity=? AND entity_id=?`, entity, id).Scan(&count)
	return count, err
}
func (s *Store) WithAudit(ctx context.Context, event Event, operation func(*sql.Tx) error) error {
	if operation == nil {
		return fmt.Errorf("operation required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := operation(tx); err != nil {
		return err
	}
	event.Actor = strings.TrimSpace(event.Actor)
	event.Action = strings.TrimSpace(event.Action)
	event.Entity = strings.TrimSpace(event.Entity)
	event.EntityID = strings.TrimSpace(event.EntityID)
	event.RequestID = strings.TrimSpace(event.RequestID)
	if event.Actor == "" || event.Action == "" || event.Entity == "" || event.EntityID == "" || event.RequestID == "" {
		return ErrInvalidEvent
	}
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO durable_audit_events(actor,action,entity,entity_id,outcome,request_id,details,occurred_at)VALUES(?,?,?,?,?,?,?,?)`, event.Actor, event.Action, event.Entity, event.EntityID, event.Outcome, event.RequestID, event.Details, formatAuditTime(s.now().UTC())); err != nil {
		return err
	}
	return tx.Commit()
}
func formatAuditTime(value time.Time) string { return value.UTC().Format(time.RFC3339Nano) }
