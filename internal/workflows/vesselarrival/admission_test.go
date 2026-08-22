package vesselarrival

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestVesselArrivalAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "arrival-1", Actor: "operator", Role: "port_planner", Priority: 3, Units: 1, ScheduledAt: now.Add(91 * time.Minute), ExpiresAt: now.Add(151 * time.Minute), Attributes: map[string]string{"vessel": "primary", "tide": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "arrival-1" || decision.Attribute("vessel") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
