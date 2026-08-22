package safetyescalation

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestSafetyEscalationAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "escalation-1", Actor: "operator", Role: "safety_commander", Priority: 5, Units: 1, ScheduledAt: now.Add(3 * time.Minute), ExpiresAt: now.Add(63 * time.Minute), Attributes: map[string]string{"incident": "primary", "regulator": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "escalation-1" || decision.Attribute("incident") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
