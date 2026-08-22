package backoff

import (
	"context"
	"testing"
	"time"
)

func TestBackoffControllerLifecycleContract(t *testing.T) {
	if err := ValidateBackoffController(context.Background(), "ready", time.Now().Add(-time.Minute)); err == nil {
		t.Fatalf("expired window was accepted")
	}
}
