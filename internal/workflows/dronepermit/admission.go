package dronepermit

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "permit", RequiredRole: "airspace_reviewer", MinPriority: 3, MaxUnits: 6, MinimumLead: 120 * time.Minute, RequiredAttributes: []string{"drone", "corridor"}}, now)
}
