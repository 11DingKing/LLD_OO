package incident

import (
	"context"
	"testing"
	"time"
)

func TestHealthyIncidentController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Escalate(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateIncidentController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestIncidentControllerRepeat(t *testing.T) {
	if _, err := New().Escalate(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
