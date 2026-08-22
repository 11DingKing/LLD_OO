package maintenancewindow

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "maintenance", RequiredRole: "road_engineer", MinPriority: 3, MaxUnits: 40, MinimumLead: 180 * time.Minute, RequiredAttributes: []string{"segment", "permit"}}, now)
}
