package close

import (
	"context"
	"testing"
	"time"
)

func TestCloseControllerReleaseContract(t *testing.T) {
	c := New()
	_, _ = c.Flush(context.Background(), "", 1)
	finished := make(chan struct{})
	go func() { _, _ = c.Flush(context.Background(), "second", 1); close(finished) }()
	select {
	case <-finished:
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("resource was not released")
	}
}
