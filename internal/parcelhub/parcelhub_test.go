package parcelhub

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLaneLeaseAndBatchCompletion(t *testing.T) {
	store, err := Open(t.TempDir()+"/hub.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	intake := Intake{Batch: Batch{ID: "b1", Hub: "Wuhan"}, Lane: "lane-7", Parcels: []Parcel{{ID: "p1", PostalCode: "430000", Service: "express"}, {ID: "p2", PostalCode: "100000", Service: "standard"}}}
	if err := store.Intake(ctx, intake, "team-a"); err != nil {
		t.Fatal(err)
	}
	other := intake
	other.Batch.ID = "b2"
	for i := range other.Parcels {
		other.Parcels[i].ID += "-b"
	}
	if err := store.Intake(ctx, other, "team-b"); !errors.Is(err, ErrLaneBusy) {
		t.Fatalf("lane conflict=%v", err)
	}
	p, _ := store.Next(ctx, "b1")
	_ = store.RecordDecision(ctx, p.ID, RouteDecision{Route: "north"}, nil)
	p, _ = store.Next(ctx, "b1")
	_ = store.RecordDecision(ctx, p.ID, RouteDecision{}, errors.New("invalid postal code"))
	if err := store.Complete(ctx, "b1", "team-a"); err != nil {
		t.Fatal(err)
	}
	owner, _ := store.LaneOwner(ctx, "Wuhan", "lane-7")
	if owner != "" {
		t.Fatalf("lane owner=%q", owner)
	}
	batch, _ := store.Batch(ctx, "b1")
	if batch.Status != "complete" || batch.RoutedCount != 1 || batch.FailedCount != 1 {
		t.Fatalf("batch=%+v", batch)
	}
}
func TestRetryDoesNotInflateFinalCounters(t *testing.T) {
	now := time.Now()
	store, _ := Open(t.TempDir()+"/retry.db", func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.Intake(ctx, Intake{Batch: Batch{ID: "b", Hub: "H"}, Lane: "l", Parcels: []Parcel{{ID: "p", PostalCode: "x", Service: "s"}}}, "o")
	p, _ := store.Next(ctx, "b")
	_ = store.RecordDecision(ctx, p.ID, RouteDecision{Retryable: true}, errors.New("rules unavailable"))
	batch, _ := store.Batch(ctx, "b")
	if batch.RoutedCount != 0 || batch.FailedCount != 0 {
		t.Fatalf("retry counted=%+v", batch)
	}
	p, _ = store.Next(ctx, "b")
	if p.Attempts != 1 {
		t.Fatalf("attempts=%d", p.Attempts)
	}
	_ = store.RecordDecision(ctx, "p", RouteDecision{Route: "fallback"}, nil)
	batch, _ = store.Batch(ctx, "b")
	if batch.RoutedCount != 1 || batch.FailedCount != 0 {
		t.Fatalf("final=%+v", batch)
	}
}
