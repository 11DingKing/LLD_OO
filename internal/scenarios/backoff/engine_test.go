package backoff

import (
	"context"
	"testing"
	"time"
)

func TestHealthyBackoffController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Next(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateBackoffController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestBackoffControllerRepeat(t *testing.T) {
	if _, err := New().Next(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
