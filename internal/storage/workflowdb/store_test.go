package workflowdb

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestStorePersistsStateAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Seed(context.Background(), "rail", "plan-1", "planned", "dispatcher"); err != nil {
		t.Fatal(err)
	}
	if err := first.Transition(context.Background(), "rail", "plan-1", "planned", "active"); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	item, err := second.Get(context.Background(), "rail", "plan-1")
	if err != nil {
		t.Fatal(err)
	}
	if item.State != "active" || len(item.History) != 2 {
		t.Fatalf("restored item = %+v", item)
	}
}

func TestApplyBatchRollsBackEveryChange(t *testing.T) {
	store, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	_ = store.Seed(ctx, "batch", "first", "queued", "ops")
	_ = store.Seed(ctx, "batch", "second", "closed", "ops")
	err = store.ApplyBatch(ctx, "batch", []Change{{ID: "first", Expected: "queued", Next: "active"}, {ID: "second", Expected: "queued", Next: "active"}})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("batch error = %v", err)
	}
	item, _ := store.Get(ctx, "batch", "first")
	if item.State != "queued" {
		t.Fatalf("partial batch state = %s", item.State)
	}
}

func TestClaimAllowsOneOwner(t *testing.T) {
	store, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.Claim(ctx, "claims", "incident", "alice"); err != nil {
		t.Fatal(err)
	}
	if err := store.Claim(ctx, "claims", "incident", "bob"); !errors.Is(err, ErrConflict) {
		t.Fatalf("second claim = %v", err)
	}
}
