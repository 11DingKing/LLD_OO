package archivewriter

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestArchiveWriterAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "archive-1", Actor: "operator", Role: "records_officer", Priority: 1, Units: 1, ScheduledAt: now.Add(31 * time.Minute), ExpiresAt: now.Add(91 * time.Minute), Attributes: map[string]string{"object": "primary", "retention": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "archive-1" || decision.Attribute("object") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
