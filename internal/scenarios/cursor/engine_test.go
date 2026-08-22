package cursor

import (
	"context"
	"testing"
	"time"
)

func TestHealthyCursorController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Page(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateCursorController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestCursorControllerRepeat(t *testing.T) {
	if _, err := New().Page(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
