package telemetry

import (
	"context"
	"testing"
)

func TestTelemetryControllerMissingValueContract(t *testing.T) {
	c := New()
	c.seen = nil
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("missing value panicked: %v", recovered)
		}
	}()
	if _, err := c.Read(context.Background(), "missing", 1); err != nil {
		t.Fatalf("missing value returned error: %v", err)
	}
}
