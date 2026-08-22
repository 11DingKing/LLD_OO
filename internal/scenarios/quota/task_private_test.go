package quota

import (
	"context"
	"testing"
)

func TestQuotaControllerLifecycleContract(t *testing.T) {
	c := New()
	c.SetState("closed")
	if _, err := c.Consume(context.Background(), "closed", 1); err == nil {
		t.Fatalf("closed operation was accepted")
	}
}
