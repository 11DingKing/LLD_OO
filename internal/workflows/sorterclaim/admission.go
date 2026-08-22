package sorterclaim

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "sorter", RequiredRole: "shift_lead", MinPriority: 1, MaxUnits: 10, MinimumLead: 3 * time.Minute, RequiredAttributes: []string{"team", "chute"}}, now)
}
