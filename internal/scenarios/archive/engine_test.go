package archive

import (
	"context"
	"testing"
	"time"
)

func TestHealthyArchiveController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Write(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateArchiveController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestArchiveControllerRepeat(t *testing.T) {
	if _, err := New().Write(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
