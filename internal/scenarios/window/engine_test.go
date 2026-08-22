package window

import (
	"context"
	"testing"
	"time"
)

func TestHealthyWindowController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Accept(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateWindowController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestWindowControllerRepeat(t *testing.T) {
	if _, err := New().Accept(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
