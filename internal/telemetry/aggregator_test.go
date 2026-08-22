package telemetry

import (
	"context"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/model"
	"path/filepath"
	"testing"
	"time"
)

func TestTelemetryLatestAndAverage(t *testing.T) {
	s, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.DB.ExecContext(context.Background(), `INSERT INTO route_plans(name,mode,status,capacity,version,start_at,end_at) VALUES('telemetry','road','published',100,1,datetime('now'),datetime('now','+1 hour'))`)
	if err != nil {
		t.Fatal(err)
	}
	a := New(s)
	now := time.Now()
	if err := a.Ingest(context.Background(), model.Telemetry{VehicleID: "V1", PlanID: 1, Speed: 60, Temperature: 20, At: now}); err != nil {
		t.Fatal(err)
	}
	got, err := a.Latest(context.Background(), "V1")
	if err != nil || got.Speed != 60 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
