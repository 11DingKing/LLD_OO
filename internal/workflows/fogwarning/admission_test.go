package fogwarning

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestFogWarningAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "warning-1", Actor: "operator", Role: "safety_officer", Priority: 4, Units: 1, ScheduledAt: now.Add(3 * time.Minute), ExpiresAt: now.Add(63 * time.Minute), Attributes: map[string]string{"visibility": "primary", "sector": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "warning-1" || decision.Attribute("visibility") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
