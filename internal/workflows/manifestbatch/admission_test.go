package manifestbatch

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestManifestBatchAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "manifest-1", Actor: "operator", Role: "cargo_supervisor", Priority: 1, Units: 1, ScheduledAt: now.Add(21 * time.Minute), ExpiresAt: now.Add(81 * time.Minute), Attributes: map[string]string{"voyage": "primary", "customs": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "manifest-1" || decision.Attribute("voyage") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
