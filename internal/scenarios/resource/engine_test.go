package resource

import (
	"context"
	"testing"
	"time"
)

func TestHealthyResourceController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Use(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateResourceController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestResourceControllerRepeat(t *testing.T) {
	if _, err := New().Use(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
