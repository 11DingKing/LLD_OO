package heartbeat

import (
	"context"
	"testing"
	"time"
)

func TestHealthyHeartbeatController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Wait(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateHeartbeatController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestHeartbeatControllerRepeat(t *testing.T) {
	if _, err := New().Wait(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
