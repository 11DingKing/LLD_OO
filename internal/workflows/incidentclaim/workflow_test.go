package incidentclaim

import (
	"context"
	"testing"
	"time"
)

func TestIncidentClaimHealthyWorkflow(t *testing.T) {
	r := New()
	if err := r.Claim(context.Background(), "job", "alice"); err != nil {
		t.Fatal(err)
	}
	if r.Owner("job") != "alice" {
		t.Fatal("owner missing")
	}
	_ = time.Second
}
