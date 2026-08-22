package filter

import (
	"context"
	"testing"
	"time"
)

func TestHealthyFilterController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Select(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateFilterController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestFilterControllerRepeat(t *testing.T) {
	if _, err := New().Select(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
