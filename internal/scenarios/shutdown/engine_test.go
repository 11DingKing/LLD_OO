package shutdown

import (
	"context"
	"testing"
	"time"
)

func TestHealthyShutdownController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Drain(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateShutdownController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestShutdownControllerRepeat(t *testing.T) {
	if _, err := New().Drain(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
