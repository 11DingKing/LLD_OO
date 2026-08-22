package telemetry

import (
	"context"
	"testing"
	"time"
)

func TestHealthyTelemetryController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Read(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateTelemetryController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestTelemetryControllerRepeat(t *testing.T) {
	if _, err := New().Read(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
