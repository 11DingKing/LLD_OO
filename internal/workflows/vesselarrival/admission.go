package vesselarrival

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "arrival", RequiredRole: "port_planner", MinPriority: 3, MaxUnits: 50, MinimumLead: 90 * time.Minute, RequiredAttributes: []string{"vessel", "tide"}}, now)
}
