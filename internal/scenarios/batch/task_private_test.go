package batch

import (
	"context"
	"errors"
	"testing"
)

func TestBatchControllerErrorContract(t *testing.T) {
	if _, err := New().Apply(context.Background(), "bad", -1); !errors.Is(err, ErrBatch) {
		t.Fatalf("operation hid the failure: %v", err)
	}
}
