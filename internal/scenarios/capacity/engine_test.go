package capacity

import (
	"context"
	"testing"
	"time"
)

func TestHealthyCapacityController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Reserve(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateCapacityController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestCapacityControllerRepeat(t *testing.T) {
	if _, err := New().Reserve(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
