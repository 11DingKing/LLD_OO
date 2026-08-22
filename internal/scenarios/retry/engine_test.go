package retry

import (
	"context"
	"testing"
	"time"
)

func TestHealthyRetryController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Run(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateRetryController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestRetryControllerRepeat(t *testing.T) {
	if _, err := New().Run(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
