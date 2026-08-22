package aggregate

import (
	"context"
	"testing"
	"time"
)

func TestHealthyAggregateController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Add(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateAggregateController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestAggregateControllerRepeat(t *testing.T) {
	if _, err := New().Add(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
