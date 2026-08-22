package close

import (
	"context"
	"testing"
	"time"
)

func TestHealthyCloseController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Flush(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateCloseController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestCloseControllerRepeat(t *testing.T) {
	if _, err := New().Flush(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
