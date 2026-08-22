package dronepermit

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestDronePermitAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "permit-1", Actor: "operator", Role: "airspace_reviewer", Priority: 3, Units: 1, ScheduledAt: now.Add(121 * time.Minute), ExpiresAt: now.Add(181 * time.Minute), Attributes: map[string]string{"drone": "primary", "corridor": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "permit-1" || decision.Attribute("drone") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
