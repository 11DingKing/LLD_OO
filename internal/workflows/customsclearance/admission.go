package customsclearance

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "clearance", RequiredRole: "customs_officer", MinPriority: 5, MaxUnits: 300, MinimumLead: 60 * time.Minute, RequiredAttributes: []string{"declaration", "container"}}, now)
}
