package billinghandoff

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "invoice", RequiredRole: "billing_operator", MinPriority: 4, MaxUnits: 75, MinimumLead: 30 * time.Minute, RequiredAttributes: []string{"currency", "settlement"}}, now)
}
