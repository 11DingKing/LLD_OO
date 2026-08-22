package sorterclaim

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestSorterClaimAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "sorter-1", Actor: "operator", Role: "shift_lead", Priority: 1, Units: 1, ScheduledAt: now.Add(4 * time.Minute), ExpiresAt: now.Add(64 * time.Minute), Attributes: map[string]string{"team": "primary", "chute": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "sorter-1" || decision.Attribute("team") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
