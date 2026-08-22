package snapshot

import (
	"context"
	"testing"
	"time"
)

func TestHealthySnapshotController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.List(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateSnapshotController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestSnapshotControllerRepeat(t *testing.T) {
	if _, err := New().List(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
