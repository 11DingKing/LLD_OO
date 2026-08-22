package priority

import (
	"context"
	"testing"
	"time"
)

func TestHealthyPriorityController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Choose(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidatePriorityController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestPriorityControllerRepeat(t *testing.T) {
	if _, err := New().Choose(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
