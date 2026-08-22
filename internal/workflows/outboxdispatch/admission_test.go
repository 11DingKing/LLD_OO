package outboxdispatch

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestOutboxDispatchAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "event-1", Actor: "operator", Role: "event_dispatcher", Priority: 2, Units: 1, ScheduledAt: now.Add(2 * time.Minute), ExpiresAt: now.Add(62 * time.Minute), Attributes: map[string]string{"topic": "primary", "partition": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "event-1" || decision.Attribute("topic") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
