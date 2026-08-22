package railhandover

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestRailHandoverAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "consist-1", Actor: "operator", Role: "rail_dispatcher", Priority: 3, Units: 1, ScheduledAt: now.Add(46 * time.Minute), ExpiresAt: now.Add(106 * time.Minute), Attributes: map[string]string{"locomotive": "primary", "crew": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "consist-1" || decision.Attribute("locomotive") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
