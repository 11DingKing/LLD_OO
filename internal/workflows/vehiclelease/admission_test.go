package vehiclelease

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestVehicleLeaseAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "vehicle-1", Actor: "operator", Role: "depot_dispatcher", Priority: 2, Units: 1, ScheduledAt: now.Add(31 * time.Minute), ExpiresAt: now.Add(91 * time.Minute), Attributes: map[string]string{"depot": "primary", "route": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "vehicle-1" || decision.Attribute("depot") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
