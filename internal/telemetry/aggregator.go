package telemetry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"sync"
	"time"
)

var ErrNoTelemetry = errors.New("telemetry unavailable")

type Aggregator struct {
	store *db.Store
	mu    sync.RWMutex
	cache map[string]model.Telemetry
}

func New(store *db.Store) *Aggregator {
	return &Aggregator{store: store, cache: make(map[string]model.Telemetry)}
}
func (a *Aggregator) Ingest(ctx context.Context, t model.Telemetry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if t.VehicleID == "" || t.PlanID < 1 || t.At.IsZero() {
		return fmt.Errorf("telemetry identity, plan and observation time are required")
	}
	_, err := a.store.DB.ExecContext(ctx, `INSERT INTO telemetry(vehicle_id,plan_id,speed,temperature,at) VALUES(?,?,?,?,?)`, t.VehicleID, t.PlanID, t.Speed, t.Temperature, t.At.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("ingest telemetry: %w", err)
	}
	a.mu.Lock()
	if current, exists := a.cache[t.VehicleID]; !exists || !t.At.Before(current.At) {
		a.cache[t.VehicleID] = t
	}
	a.mu.Unlock()
	return nil
}
func (a *Aggregator) Latest(ctx context.Context, vehicle string) (model.Telemetry, error) {
	a.mu.RLock()
	if t, ok := a.cache[vehicle]; ok {
		a.mu.RUnlock()
		return t, nil
	}
	a.mu.RUnlock()
	var t model.Telemetry
	var at string
	err := a.store.DB.QueryRowContext(ctx, `SELECT vehicle_id,plan_id,speed,temperature,at FROM telemetry WHERE vehicle_id=? ORDER BY at DESC,id DESC LIMIT 1`, vehicle).Scan(&t.VehicleID, &t.PlanID, &t.Speed, &t.Temperature, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNoTelemetry
	}
	if err != nil {
		return t, err
	}
	t.At, _ = time.Parse(time.RFC3339Nano, at)
	a.mu.Lock()
	if current, exists := a.cache[vehicle]; !exists || !t.At.Before(current.At) {
		a.cache[vehicle] = t
	} else {
		t = current
	}
	a.mu.Unlock()
	return t, nil
}
func (a *Aggregator) AverageSpeed(ctx context.Context, planID int64) (float64, error) {
	var value sql.NullFloat64
	err := a.store.DB.QueryRowContext(ctx, `SELECT AVG(speed) FROM telemetry WHERE plan_id=?`, planID).Scan(&value)
	if err != nil {
		return 0, err
	}
	if !value.Valid {
		return 0, ErrNoTelemetry
	}
	return value.Float64, nil
}
