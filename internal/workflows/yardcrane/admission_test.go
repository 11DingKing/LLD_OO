package yardcrane

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestYardCraneAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "lift-1", Actor: "operator", Role: "crane_operator", Priority: 2, Units: 1, ScheduledAt: now.Add(16 * time.Minute), ExpiresAt: now.Add(76 * time.Minute), Attributes: map[string]string{"crane": "primary", "container": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "lift-1" || decision.Attribute("crane") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
