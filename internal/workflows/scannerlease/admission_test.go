package scannerlease

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestScannerLeaseAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "screening-1", Actor: "operator", Role: "security_operator", Priority: 1, Units: 1, ScheduledAt: now.Add(6 * time.Minute), ExpiresAt: now.Add(66 * time.Minute), Attributes: map[string]string{"scanner": "primary", "checkpoint": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "screening-1" || decision.Attribute("scanner") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
