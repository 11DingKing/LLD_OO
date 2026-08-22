package escortassignment

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestEscortAssignmentAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "escort-1", Actor: "operator", Role: "security_planner", Priority: 5, Units: 1, ScheduledAt: now.Add(46 * time.Minute), ExpiresAt: now.Add(106 * time.Minute), Attributes: map[string]string{"convoy": "primary", "officer": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "escort-1" || decision.Attribute("convoy") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
