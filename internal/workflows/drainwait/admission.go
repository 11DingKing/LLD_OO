package drainwait

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "shutdown", RequiredRole: "yard_operator", MinPriority: 2, MaxUnits: 10, MinimumLead: 5 * time.Minute, RequiredAttributes: []string{"zone", "pump"}}, now)
}
