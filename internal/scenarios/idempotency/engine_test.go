package idempotency

import (
	"context"
	"testing"
	"time"
)

func TestHealthyIdempotencyController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Accept(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateIdempotencyController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestIdempotencyControllerRepeat(t *testing.T) {
	if _, err := New().Accept(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
