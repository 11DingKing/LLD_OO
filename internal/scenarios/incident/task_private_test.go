package incident

import (
	"context"
	"errors"
	"testing"
)

func TestIncidentControllerErrorContract(t *testing.T) {
	if _, err := New().Escalate(context.Background(), "bad", -1); !errors.Is(err, ErrIncident) {
		t.Fatalf("operation hid the failure: %v", err)
	}
}
