package deadline

import (
	"context"
	"testing"
	"time"
)

func TestHealthyDeadlineController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Submit(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateDeadlineController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestDeadlineControllerRepeat(t *testing.T) {
	if _, err := New().Submit(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
