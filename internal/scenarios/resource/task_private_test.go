package resource

import (
	"context"
	"testing"
	"time"
)

func TestResourceControllerReleaseContract(t *testing.T) {
	c := New()
	_, _ = c.Use(context.Background(), "", 1)
	finished := make(chan struct{})
	go func() { _, _ = c.Use(context.Background(), "second", 1); close(finished) }()
	select {
	case <-finished:
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("resource was not released")
	}
}
