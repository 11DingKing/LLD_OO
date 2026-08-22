package dispatch

import (
	"context"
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
