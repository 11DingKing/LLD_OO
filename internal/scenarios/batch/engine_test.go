package batch

import (
	"context"
	"testing"
	"time"
)

func TestHealthyBatchController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Apply(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateBatchController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestBatchControllerRepeat(t *testing.T) {
	if _, err := New().Apply(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
