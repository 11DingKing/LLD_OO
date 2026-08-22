package signalretry

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestSignalRetryAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "signal-1", Actor: "operator", Role: "network_dispatcher", Priority: 5, Units: 1, ScheduledAt: now.Add(4 * time.Minute), ExpiresAt: now.Add(64 * time.Minute), Attributes: map[string]string{"block": "primary", "aspect": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "signal-1" || decision.Attribute("block") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
