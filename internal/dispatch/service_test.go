package dispatch

import (
	"context"
	"errors"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"path/filepath"
	"testing"
	"time"
)

func TestPlanPublishReserveWorkflow(t *testing.T) {
	s, err := db.Open(filepath.Join(t.TempDir(), "d.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := New(s)
	op := model.Operator{ID: 1, Role: model.RoleDispatcher, Active: true}
	p, err := svc.CreatePlan(context.Background(), op, "night rail", "rail", 100, time.Now(), time.Now().Add(time.Hour), "r1")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Publish(context.Background(), op, p.ID, 1, "r2"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Reserve(context.Background(), op, p.ID, "V1", 40, "k1", "r3"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Reserve(context.Background(), op, p.ID, "V2", 70, "k2", "r4"); err == nil {
		t.Fatal("capacity accepted")
	}
}

func TestReservationReplayReturnsStoredResultBeforeCapacityCheck(t *testing.T) {
	s, err := db.Open(filepath.Join(t.TempDir(), "replay.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := New(s)
	op := model.Operator{ID: 1, Role: model.RoleDispatcher, Active: true}
	plan, err := svc.CreatePlan(context.Background(), op, "full rail", "rail", 10, time.Now(), time.Now().Add(time.Hour), "create")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Publish(context.Background(), op, plan.ID, 1, "publish"); err != nil {
		t.Fatal(err)
	}
	first, err := svc.Reserve(context.Background(), op, plan.ID, "V1", 10, "stable-key", "reserve")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := svc.Reserve(context.Background(), op, plan.ID, "V1", 10, "stable-key", "replay")
	if err != nil || replay != first {
		t.Fatalf("replay=%+v first=%+v err=%v", replay, first, err)
	}
	if _, err := svc.Reserve(context.Background(), op, plan.ID, "V2", 9, "stable-key", "conflict"); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("payload conflict=%v", err)
	}
}
