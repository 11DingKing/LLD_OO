package passengertransfer

import (
	"context"
	"testing"
)

func TestPassengerTransferAppliesValidBatch(t *testing.T) {
	ctx := context.Background()
	planner, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer planner.Close()
	_ = planner.Seed(ctx, "first", "queued")
	_ = planner.Seed(ctx, "second", "queued")
	if err := planner.Apply(ctx, []Change{{ID: "first", Expected: "queued", Next: "active"}, {ID: "second", Expected: "queued", Next: "active"}}); err != nil {
		t.Fatal(err)
	}
	first, _ := planner.State(ctx, "first")
	second, _ := planner.State(ctx, "second")
	if first != "active" || second != "active" {
		t.Fatalf("batch state first=%s second=%s", first, second)
	}
}
