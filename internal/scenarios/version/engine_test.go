package version

import (
	"context"
	"testing"
	"time"
)

func TestHealthyVersionController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Update(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateVersionController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestVersionControllerRepeat(t *testing.T) {
	if _, err := New().Update(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
