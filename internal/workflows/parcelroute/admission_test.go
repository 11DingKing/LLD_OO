package parcelroute

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestParcelRouteAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "route-1", Actor: "operator", Role: "sort_supervisor", Priority: 1, Units: 1, ScheduledAt: now.Add(11 * time.Minute), ExpiresAt: now.Add(71 * time.Minute), Attributes: map[string]string{"hub": "primary", "lane": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "route-1" || decision.Attribute("hub") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
