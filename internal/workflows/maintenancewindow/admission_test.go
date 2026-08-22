package maintenancewindow

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestMaintenanceWindowAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "maintenance-1", Actor: "operator", Role: "road_engineer", Priority: 3, Units: 1, ScheduledAt: now.Add(181 * time.Minute), ExpiresAt: now.Add(241 * time.Minute), Attributes: map[string]string{"segment": "primary", "permit": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "maintenance-1" || decision.Attribute("segment") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
