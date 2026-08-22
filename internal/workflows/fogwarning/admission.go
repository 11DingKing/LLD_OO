package fogwarning

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "warning", RequiredRole: "safety_officer", MinPriority: 4, MaxUnits: 60, MinimumLead: 2 * time.Minute, RequiredAttributes: []string{"visibility", "sector"}}, now)
}
