package cancel

import (
	"context"
	"errors"
	"testing"
)

func TestCancelControllerCancellationContract(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Cancel(ctx, "cancel", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost: %v", err)
	}
}
