package manifestbatch

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "manifest", RequiredRole: "cargo_supervisor", MinPriority: 1, MaxUnits: 250, MinimumLead: 20 * time.Minute, RequiredAttributes: []string{"voyage", "customs"}}, now)
}
