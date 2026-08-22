package airslot

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestAirSlotAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "slot-1", Actor: "operator", Role: "tower_controller", Priority: 4, Units: 1, ScheduledAt: now.Add(61 * time.Minute), ExpiresAt: now.Add(121 * time.Minute), Attributes: map[string]string{"runway": "primary", "flight": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "slot-1" || decision.Attribute("runway") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
