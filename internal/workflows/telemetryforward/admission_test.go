package telemetryforward

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestTelemetryForwardAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "telemetry-1", Actor: "operator", Role: "monitoring_operator", Priority: 1, Units: 1, ScheduledAt: now.Add(2 * time.Minute), ExpiresAt: now.Add(62 * time.Minute), Attributes: map[string]string{"vehicle": "primary", "stream": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "telemetry-1" || decision.Attribute("vehicle") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
