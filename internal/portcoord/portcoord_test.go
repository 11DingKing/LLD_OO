package portcoord

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPlanRejectsOverlapAndHonorsCraneOrder(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/port.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	_ = store.RegisterBerth(ctx, Berth{ID: "b1", Terminal: "T1", MaxDraft: 15, Available: true})
	request := PlanRequest{Call: VesselCall{ID: "c1", Vessel: "ship-a", Terminal: "T1", ETA: now, ETD: now.Add(2 * time.Hour), DraftMeters: 10}, PreferredBerths: []string{"b1"}, Jobs: []CraneJob{{ID: "j1", Crane: "q1", Operation: "unload", Sequence: 1}, {ID: "j2", Crane: "q1", Operation: "load", Sequence: 2}}}
	if _, err := store.PlanCall(ctx, request); err != nil {
		t.Fatal(err)
	}
	request.Call.ID = "c2"
	request.Call.Vessel = "ship-b"
	if _, err := store.PlanCall(ctx, request); !errors.Is(err, ErrBerthConflict) {
		t.Fatalf("overlap=%v", err)
	}
	if err := store.Arrive(ctx, "c1", 1); err != nil {
		t.Fatal(err)
	}
	job, err := store.StartNextJob(ctx, "c1", "q1")
	if err != nil || job.ID != "j1" {
		t.Fatalf("job=%+v err=%v", job, err)
	}
	if _, err := store.StartNextJob(ctx, "c1", "q1"); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("second job=%v", err)
	}
	_ = store.CompleteJob(ctx, "j1")
	job, err = store.StartNextJob(ctx, "c1", "q1")
	if err != nil || job.ID != "j2" {
		t.Fatalf("next=%+v err=%v", job, err)
	}
}
func TestDepartureRequiresEveryCraneJob(t *testing.T) {
	now := time.Now().UTC()
	store, _ := Open(t.TempDir()+"/depart.db", func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.RegisterBerth(ctx, Berth{ID: "b", Terminal: "T", MaxDraft: 20, Available: true})
	_, _ = store.PlanCall(ctx, PlanRequest{Call: VesselCall{ID: "c", Vessel: "v", Terminal: "T", ETA: now, ETD: now.Add(time.Hour), DraftMeters: 5}, PreferredBerths: []string{"b"}, Jobs: []CraneJob{{ID: "j", Crane: "q", Operation: "load", Sequence: 1}}})
	_ = store.Arrive(ctx, "c", 1)
	if err := store.Depart(ctx, "c", 2); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("early depart=%v", err)
	}
	_, _ = store.StartNextJob(ctx, "c", "q")
	_ = store.CompleteJob(ctx, "j")
	if err := store.Depart(ctx, "c", 2); err != nil {
		t.Fatal(err)
	}
	call, _ := store.Call(ctx, "c")
	if call.Status != "departed" || call.Version != 3 {
		t.Fatalf("call=%+v", call)
	}
}
