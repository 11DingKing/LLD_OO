package platformslot

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestPlatformSlotAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "platform-1", Actor: "operator", Role: "station_controller", Priority: 4, Units: 1, ScheduledAt: now.Add(6 * time.Minute), ExpiresAt: now.Add(66 * time.Minute), Attributes: map[string]string{"train": "primary", "platform": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "platform-1" || decision.Attribute("train") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
