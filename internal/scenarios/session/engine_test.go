package session

import (
	"context"
	"testing"
	"time"
)

func TestHealthySessionController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Check(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateSessionController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestSessionControllerRepeat(t *testing.T) {
	if _, err := New().Check(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
