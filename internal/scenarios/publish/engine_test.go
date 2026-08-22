package publish

import (
	"context"
	"testing"
	"time"
)

func TestHealthyPublishController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Advance(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidatePublishController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestPublishControllerRepeat(t *testing.T) {
	if _, err := New().Advance(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
