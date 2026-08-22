package role

import (
	"context"
	"testing"
	"time"
)

func TestHealthyRoleController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Authorize(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateRoleController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestRoleControllerRepeat(t *testing.T) {
	if _, err := New().Authorize(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
