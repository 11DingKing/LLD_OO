package incidentclaim

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "incident", RequiredRole: "duty_officer", MinPriority: 5, MaxUnits: 25, MinimumLead: 2 * time.Minute, RequiredAttributes: []string{"location", "severity"}}, now)
}
