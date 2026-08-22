package escortassignment

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "escort", RequiredRole: "security_planner", MinPriority: 5, MaxUnits: 15, MinimumLead: 45 * time.Minute, RequiredAttributes: []string{"convoy", "officer"}}, now)
}
