package truckplatoon

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestTruckPlatoonAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "platoon-1", Actor: "operator", Role: "fleet_dispatcher", Priority: 2, Units: 1, ScheduledAt: now.Add(21 * time.Minute), ExpiresAt: now.Add(81 * time.Minute), Attributes: map[string]string{"leader": "primary", "corridor": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "platoon-1" || decision.Attribute("leader") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
