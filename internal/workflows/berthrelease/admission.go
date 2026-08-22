package berthrelease

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "berth", RequiredRole: "harbor_master", MinPriority: 2, MaxUnits: 80, MinimumLead: 30 * time.Minute, RequiredAttributes: []string{"vessel", "berth"}}, now)
}
