package customsclearance

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestCustomsClearanceAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "clearance-1", Actor: "operator", Role: "customs_officer", Priority: 5, Units: 1, ScheduledAt: now.Add(61 * time.Minute), ExpiresAt: now.Add(121 * time.Minute), Attributes: map[string]string{"declaration": "primary", "container": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "clearance-1" || decision.Attribute("declaration") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
