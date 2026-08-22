package safetyescalation

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "escalation", RequiredRole: "safety_commander", MinPriority: 5, MaxUnits: 30, MinimumLead: 2 * time.Minute, RequiredAttributes: []string{"incident", "regulator"}}, now)
}
