package auditpublish

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "audit", RequiredRole: "compliance_publisher", MinPriority: 3, MaxUnits: 100, MinimumLead: 15 * time.Minute, RequiredAttributes: []string{"regulator", "report"}}, now)
}
