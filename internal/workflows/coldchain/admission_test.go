package coldchain

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestColdChainAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "container-1", Actor: "operator", Role: "quality_officer", Priority: 1, Units: 1, ScheduledAt: now.Add(16 * time.Minute), ExpiresAt: now.Add(76 * time.Minute), Attributes: map[string]string{"temperature": "primary", "seal": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "container-1" || decision.Attribute("temperature") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
