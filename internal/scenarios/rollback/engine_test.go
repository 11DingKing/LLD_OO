package rollback

import (
	"context"
	"testing"
	"time"
)

func TestHealthyRollbackController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Commit(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateRollbackController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestRollbackControllerRepeat(t *testing.T) {
	if _, err := New().Commit(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
