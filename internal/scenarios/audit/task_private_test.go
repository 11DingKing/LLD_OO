package audit

import (
	"context"
	"errors"
	"testing"
)

func TestAuditControllerErrorContract(t *testing.T) {
	if _, err := New().Record(context.Background(), "bad", -1); !errors.Is(err, ErrAuditRecord) {
		t.Fatalf("operation hid the failure: %v", err)
	}
}
