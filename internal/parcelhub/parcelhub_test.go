package parcelhub

import (
	"context"
	"errors"
	"sync/atomic"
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
	_ = store.RecordDecision(ctx, p.ID, p.ClaimToken, RouteDecision{Route: "north"}, nil)
	p, _ = store.Next(ctx, "b1")
	_ = store.RecordDecision(ctx, p.ID, p.ClaimToken, RouteDecision{}, errors.New("invalid postal code"))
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

type gatedRouter struct {
	entered chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (r *gatedRouter) Route(context.Context, Parcel) (RouteDecision, error) {
	r.calls.Add(1)
	r.entered <- struct{}{}
	<-r.release
	return RouteDecision{Route: "north"}, nil
}

func TestProcessNextClaimsParcelBeforeCallingRouter(t *testing.T) {
	store, err := Open(t.TempDir()+"/process-claim.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.Intake(ctx, Intake{Batch: Batch{ID: "b", Hub: "Wuhan"}, Lane: "lane-1", Parcels: []Parcel{{ID: "p", PostalCode: "430000", Service: "express"}}}, "team"); err != nil {
		t.Fatal(err)
	}
	router := &gatedRouter{entered: make(chan struct{}, 1), release: make(chan struct{})}
	service, err := NewService(store, router, 3)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- service.ProcessNext(ctx, "b") }()
	<-router.entered
	if err := service.ProcessNext(ctx, "b"); !errors.Is(err, ErrBatchMissing) {
		t.Fatalf("second process=%v", err)
	}
	close(router.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if calls := router.calls.Load(); calls != 1 {
		t.Fatalf("router calls=%d", calls)
	}
}
func TestRetryDoesNotInflateFinalCounters(t *testing.T) {
	now := time.Now()
	store, _ := Open(t.TempDir()+"/retry.db", func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.Intake(ctx, Intake{Batch: Batch{ID: "b", Hub: "H"}, Lane: "l", Parcels: []Parcel{{ID: "p", PostalCode: "x", Service: "s"}}}, "o")
	p, _ := store.Next(ctx, "b")
	_ = store.RecordDecision(ctx, p.ID, p.ClaimToken, RouteDecision{Retryable: true}, errors.New("rules unavailable"))
	batch, _ := store.Batch(ctx, "b")
	if batch.RoutedCount != 0 || batch.FailedCount != 0 {
		t.Fatalf("retry counted=%+v", batch)
	}
	p, _ = store.Next(ctx, "b")
	if p.Attempts != 1 {
		t.Fatalf("attempts=%d", p.Attempts)
	}
	_ = store.RecordDecision(ctx, "p", p.ClaimToken, RouteDecision{Route: "fallback"}, nil)
	batch, _ = store.Batch(ctx, "b")
	if batch.RoutedCount != 1 || batch.FailedCount != 0 {
		t.Fatalf("final=%+v", batch)
	}
}
