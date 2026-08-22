package window

import (
	"context"
	"testing"
	"time"
)

func TestWindowControllerLifecycleContract(t *testing.T) {
	if err := ValidateWindowController(context.Background(), "ready", time.Now().Add(-time.Minute)); err == nil {
		t.Fatalf("expired window was accepted")
	}
}
