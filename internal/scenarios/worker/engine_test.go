package worker

import (
	"context"
	"testing"
	"time"
)

func TestHealthyWorkerController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Stop(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateWorkerController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestWorkerControllerRepeat(t *testing.T) {
	if _, err := New().Stop(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
