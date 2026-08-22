package scannerlease

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "screening", RequiredRole: "security_operator", MinPriority: 1, MaxUnits: 8, MinimumLead: 5 * time.Minute, RequiredAttributes: []string{"scanner", "checkpoint"}}, now)
}
