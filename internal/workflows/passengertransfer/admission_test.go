package passengertransfer

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestPassengerTransferAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "transfer-1", Actor: "operator", Role: "station_dispatcher", Priority: 2, Units: 1, ScheduledAt: now.Add(11 * time.Minute), ExpiresAt: now.Add(71 * time.Minute), Attributes: map[string]string{"journey": "primary", "platform": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "transfer-1" || decision.Attribute("journey") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
