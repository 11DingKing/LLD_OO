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

func TestLateTelemetryDoesNotReplaceLatestObservation(t *testing.T) {
	s, err := db.Open(filepath.Join(t.TempDir(), "late.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.DB.ExecContext(context.Background(), `INSERT INTO route_plans(name,mode,status,capacity,version,start_at,end_at) VALUES('late telemetry','road','published',100,1,datetime('now'),datetime('now','+1 hour'))`)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	aggregator := New(s)
	newer := model.Telemetry{VehicleID: "V2", PlanID: 1, Speed: 70, Temperature: 21, At: now}
	older := model.Telemetry{VehicleID: "V2", PlanID: 1, Speed: 30, Temperature: 18, At: now.Add(-time.Minute)}
	if err := aggregator.Ingest(context.Background(), newer); err != nil {
		t.Fatal(err)
	}
	if err := aggregator.Ingest(context.Background(), older); err != nil {
		t.Fatal(err)
	}
	latest, err := aggregator.Latest(context.Background(), "V2")
	if err != nil || latest.Speed != 70 || !latest.At.Equal(now) {
		t.Fatalf("cached latest=%+v err=%v", latest, err)
	}
	restarted := New(s)
	latest, err = restarted.Latest(context.Background(), "V2")
	if err != nil || latest.Speed != 70 || !latest.At.Equal(now) {
		t.Fatalf("persistent latest=%+v err=%v", latest, err)
	}
}
