package dedupe

import (
	"context"
	"testing"
	"time"
)

func TestHealthyDedupeController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Mark(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateDedupeController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestDedupeControllerRepeat(t *testing.T) {
	if _, err := New().Mark(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
