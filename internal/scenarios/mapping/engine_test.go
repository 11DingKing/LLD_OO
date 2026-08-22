package mapping

import (
	"context"
	"testing"
	"time"
)

func TestHealthyMappingController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Resolve(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateMappingController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestMappingControllerRepeat(t *testing.T) {
	if _, err := New().Resolve(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
