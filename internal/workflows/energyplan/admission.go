package energyplan

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "energy", RequiredRole: "fleet_manager", MinPriority: 2, MaxUnits: 150, MinimumLead: 30 * time.Minute, RequiredAttributes: []string{"vehicle", "profile"}}, now)
}
