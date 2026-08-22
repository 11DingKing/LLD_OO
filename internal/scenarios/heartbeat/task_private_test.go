package heartbeat

import (
	"context"
	"errors"
	"testing"
)

func TestHeartbeatControllerCancellationContract(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Wait(ctx, "cancel", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost: %v", err)
	}
}
