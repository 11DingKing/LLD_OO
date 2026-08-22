package dispatch

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/LLD_OO/internal/audit"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"time"
)

var ErrCapacity = errors.New("capacity exceeded")
var ErrConflict = errors.New("version conflict")
var ErrInvalidState = errors.New("invalid plan state")
var ErrIdempotencyConflict = errors.New("idempotency key payload conflict")

type Service struct {
	store *db.Store
	audit *audit.Service
}

func New(store *db.Store) *Service { return &Service{store: store, audit: audit.New(store)} }
func (s *Service) CreatePlan(ctx context.Context, op model.Operator, name, mode string, capacity int, start, end time.Time, requestID string) (model.RoutePlan, error) {
	if capacity <= 0 || end.Before(start) {
		return model.RoutePlan{}, fmt.Errorf("invalid plan window")
	}
	var plan model.RoutePlan
	err := s.store.WithTx(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO route_plans(name,mode,status,capacity,version,start_at,end_at) VALUES(?,?,?, ?,1,?,?)`, name, mode, "draft", capacity, start.UTC().Format(time.RFC3339Nano), end.UTC().Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		plan.ID, _ = result.LastInsertId()
		plan.Name = name
		plan.Mode = mode
		plan.Status = "draft"
		plan.Capacity = capacity
		plan.Version = 1
		plan.StartAt = start
		plan.EndAt = end
		return s.audit.Record(ctx, tx, model.AuditEvent{OperatorID: op.ID, Entity: "route_plan", EntityID: plan.ID, Action: "create", Outcome: "accepted", RequestID: requestID, At: time.Now()})
	})
	return plan, err
}
func (s *Service) Publish(ctx context.Context, op model.Operator, id int64, version int, requestID string) error {
	return s.store.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE route_plans SET status='published',version=version+1 WHERE id=? AND version=? AND status='draft'`, id, version)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return ErrConflict
		}
		return s.audit.Record(ctx, tx, model.AuditEvent{OperatorID: op.ID, Entity: "route_plan", EntityID: id, Action: "publish", Outcome: "accepted", RequestID: requestID, At: time.Now()})
	})
}
func (s *Service) Reserve(ctx context.Context, op model.Operator, planID int64, vehicle string, weight int, key, requestID string) (model.Reservation, error) {
	if weight <= 0 {
		return model.Reservation{}, fmt.Errorf("weight must be positive")
	}
	var r model.Reservation
	err := s.store.WithTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT id,plan_id,vehicle_id,weight,status,idempotency_key FROM reservations WHERE plan_id=? AND idempotency_key=?`, planID, key).Scan(&r.ID, &r.PlanID, &r.VehicleID, &r.Weight, &r.Status, &r.IdempotencyKey)
		if err == nil {
			if r.VehicleID != vehicle || r.Weight != weight || r.Status != "confirmed" {
				return ErrIdempotencyConflict
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var cap, used int
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT capacity,status FROM route_plans WHERE id=?`, planID).Scan(&cap, &status); err != nil {
			return err
		}
		if status != "published" {
			return ErrInvalidState
		}
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(weight),0) FROM reservations WHERE plan_id=? AND status='confirmed'`, planID).Scan(&used); err != nil {
			return err
		}
		if used+weight > cap {
			return ErrCapacity
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO reservations(plan_id,vehicle_id,weight,status,idempotency_key) VALUES(?,?,?,?,?)`, planID, vehicle, weight, "confirmed", key)
		if err != nil {
			return err
		}
		r.ID, _ = result.LastInsertId()
		r.PlanID = planID
		r.VehicleID = vehicle
		r.Weight = weight
		r.Status = "confirmed"
		r.IdempotencyKey = key
		return s.audit.Record(ctx, tx, model.AuditEvent{OperatorID: op.ID, Entity: "reservation", EntityID: r.ID, Action: "reserve", Outcome: "accepted", RequestID: requestID, At: time.Now()})
	})
	return r, err
}
func (s *Service) GetPlan(ctx context.Context, id int64) (model.RoutePlan, error) {
	var p model.RoutePlan
	var start, end string
	err := s.store.DB.QueryRowContext(ctx, `SELECT id,name,mode,status,capacity,version,start_at,end_at FROM route_plans WHERE id=?`, id).Scan(&p.ID, &p.Name, &p.Mode, &p.Status, &p.Capacity, &p.Version, &start, &end)
	if err != nil {
		return p, err
	}
	p.StartAt, _ = time.Parse(time.RFC3339Nano, start)
	p.EndAt, _ = time.Parse(time.RFC3339Nano, end)
	return p, nil
}
