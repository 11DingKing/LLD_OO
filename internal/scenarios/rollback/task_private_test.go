package rollback

import (
	"context"
	"errors"
	"testing"
)

func TestRollbackControllerErrorContract(t *testing.T) {
	if _, err := New().Commit(context.Background(), "bad", -1); !errors.Is(err, ErrAudit) {
		t.Fatalf("operation hid the failure: %v", err)
	}
}
