package priority

import (
	"context"
	"testing"
)

func TestPriorityControllerLifecycleContract(t *testing.T) {
	c := New()
	c.SetState("closed")
	if _, err := c.Choose(context.Background(), "closed", 1); err == nil {
		t.Fatalf("closed operation was accepted")
	}
}
