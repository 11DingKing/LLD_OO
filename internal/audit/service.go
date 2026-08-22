package audit

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"time"
)

type Service struct{ store *db.Store }

func New(store *db.Store) *Service { return &Service{store: store} }
func (s *Service) Record(ctx context.Context, tx *sql.Tx, event model.AuditEvent) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_events(operator_id,entity,entity_id,action,outcome,request_id,at) VALUES(?,?,?,?,?,?,?)`, event.OperatorID, event.Entity, event.EntityID, event.Action, event.Outcome, event.RequestID, event.At.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("audit record: %w", err)
	}
	return nil
}
func (s *Service) Recent(ctx context.Context, limit int) ([]model.AuditEvent, error) {
	rows, err := s.store.DB.QueryContext(ctx, `SELECT id,operator_id,entity,entity_id,action,outcome,request_id,at FROM audit_events ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.AuditEvent, 0)
	for rows.Next() {
		var e model.AuditEvent
		var at string
		if err := rows.Scan(&e.ID, &e.OperatorID, &e.Entity, &e.EntityID, &e.Action, &e.Outcome, &e.RequestID, &at); err != nil {
			return nil, err
		}
		e.At, _ = time.Parse(time.RFC3339Nano, at)
		out = append(out, e)
	}
	return out, rows.Err()
}
