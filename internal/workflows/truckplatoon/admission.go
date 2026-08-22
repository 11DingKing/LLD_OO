package truckplatoon

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "platoon", RequiredRole: "fleet_dispatcher", MinPriority: 2, MaxUnits: 12, MinimumLead: 20 * time.Minute, RequiredAttributes: []string{"leader", "corridor"}}, now)
}
