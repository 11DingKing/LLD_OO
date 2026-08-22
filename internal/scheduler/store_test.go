package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSchedulerRetriesUntilPermanentFailure(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/jobs.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	_ = store.Schedule(ctx, Job{ID: "j1", Kind: "publish", Payload: "body", MaxAttempts: 2, RunAt: now})
	jobs, err := store.Reserve(ctx, "worker-a", 1, time.Minute)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("jobs=%v err=%v", jobs, err)
	}
	failure := errors.New("offline")
	if err = store.Fail(ctx, "j1", "worker-a", failure, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	jobs, err = store.Reserve(ctx, "worker-b", 1, time.Minute)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("retry=%v err=%v", jobs, err)
	}
	if err = store.Fail(ctx, "j1", "worker-b", failure, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	job, err := store.Get(ctx, "j1")
	if err != nil || job.Status != "failed" || job.Attempts != 2 {
		t.Fatalf("job=%+v err=%v", job, err)
	}
}
func TestSchedulerLeaseAndCompletion(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, _ := Open(t.TempDir()+"/complete.db", func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.Schedule(ctx, Job{ID: "j1", Kind: "archive", MaxAttempts: 3, RunAt: now})
	first, _ := store.Reserve(ctx, "one", 1, time.Minute)
	second, _ := store.Reserve(ctx, "two", 1, time.Minute)
	if len(first) != 1 || len(second) != 0 {
		t.Fatalf("first=%v second=%v", first, second)
	}
	if err := store.Complete(ctx, "j1", "two"); !errors.Is(err, ErrOwnership) {
		t.Fatalf("wrong completion=%v", err)
	}
	if err := store.Complete(ctx, "j1", "one"); err != nil {
		t.Fatal(err)
	}
	job, _ := store.Get(ctx, "j1")
	if job.Status != "complete" || job.CompletedAt.IsZero() {
		t.Fatalf("job=%+v", job)
	}
}
