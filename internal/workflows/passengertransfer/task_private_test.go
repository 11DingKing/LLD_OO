package passengertransfer

import (
	"context"
	"errors"
	"testing"
)

func TestPassengerTransferPrivateContract(t *testing.T) {
	ctx := context.Background()
	planner, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer planner.Close()
	_ = planner.Seed(ctx, "first", "queued")
	_ = planner.Seed(ctx, "second", "closed")
	err = planner.Apply(ctx, []Change{{ID: "first", Expected: "queued", Next: "active"}, {ID: "second", Expected: "queued", Next: "active"}})
	if !errors.Is(err, ErrBatchRejected) {
		t.Fatalf("invalid batch error = %v", err)
	}
	first, _ := planner.State(ctx, "first")
	second, _ := planner.State(ctx, "second")
	if first != "queued" || second != "closed" {
		t.Fatalf("rejected batch left partial state first=%s second=%s", first, second)
	}
}
