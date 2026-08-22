package incidentclaim

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestIncidentClaimAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "incident-1", Actor: "operator", Role: "duty_officer", Priority: 5, Units: 1, ScheduledAt: now.Add(3 * time.Minute), ExpiresAt: now.Add(63 * time.Minute), Attributes: map[string]string{"location": "primary", "severity": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "incident-1" || decision.Attribute("location") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
