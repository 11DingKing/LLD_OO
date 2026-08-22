package publish

import (
	"context"
	"testing"
)

func TestPublishControllerLifecycleContract(t *testing.T) {
	c := New()
	c.SetState("closed")
	if _, err := c.Advance(context.Background(), "closed", 1); err == nil {
		t.Fatalf("closed operation was accepted")
	}
}
