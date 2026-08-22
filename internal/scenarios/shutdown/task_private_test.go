package shutdown

import (
	"context"
	"errors"
	"testing"
)

func TestShutdownControllerCancellationContract(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Drain(ctx, "cancel", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost: %v", err)
	}
}
