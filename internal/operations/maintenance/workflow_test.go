package maintenance

import (
	"context"
	"testing"
	"time"
)

func TestMaintenanceBoardLifecycle(t *testing.T) {
	b := NewBoard()
	j := Job{ID: "maintenance-1", Priority: 5, DueAt: time.Now().Add(time.Hour), Tags: []string{"smart"}}
	if err := b.Enqueue(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if err := b.Assign(j.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := b.Transition(context.Background(), j.ID, "active"); err != nil {
		t.Fatal(err)
	}
	if err := b.Transition(context.Background(), j.ID, "done"); err != nil {
		t.Fatal(err)
	}
	if b.Count("done") != 1 {
		t.Fatal("done count")
	}
	if len(b.History(j.ID)) != 3 {
		t.Fatalf("history=%v", b.History(j.ID))
	}
}
func TestMaintenanceCancellationAndIsolation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := NewBoard().CancelAll(ctx); err == nil {
		t.Fatal("cancel should be observed")
	}
	b := NewBoard()
	j := Job{ID: "x", DueAt: time.Now().Add(time.Hour), Tags: []string{"a"}}
	if err := b.Enqueue(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	snap, _ := b.Snapshot(context.Background())
	snap[0].Tags[0] = "changed"
	again, _ := b.Snapshot(context.Background())
	if again[0].Tags[0] != "a" {
		t.Fatal("snapshot alias")
	}
}
