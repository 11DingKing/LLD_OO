package auditpublish

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"testing"
	"time"
)

func TestAuditPublishAdmissionConfiguration(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := AdmissionPolicy(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	decision, err := policy.Evaluate(admission.Request{ID: "audit-1", Actor: "operator", Role: "compliance_publisher", Priority: 3, Units: 1, ScheduledAt: now.Add(16 * time.Minute), ExpiresAt: now.Add(76 * time.Minute), Attributes: map[string]string{"regulator": "primary", "report": "confirmed"}})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Key != "audit-1" || decision.Attribute("regulator") != "primary" {
		t.Fatalf("decision=%+v", decision)
	}
}
