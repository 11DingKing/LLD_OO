package yardcrane

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "lift", RequiredRole: "crane_operator", MinPriority: 2, MaxUnits: 100, MinimumLead: 15 * time.Minute, RequiredAttributes: []string{"crane", "container"}}, now)
}
