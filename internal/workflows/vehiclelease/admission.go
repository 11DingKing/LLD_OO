package vehiclelease

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "vehicle", RequiredRole: "depot_dispatcher", MinPriority: 2, MaxUnits: 30, MinimumLead: 30 * time.Minute, RequiredAttributes: []string{"depot", "route"}}, now)
}
