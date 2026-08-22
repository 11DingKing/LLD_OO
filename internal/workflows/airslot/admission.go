package airslot

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "slot", RequiredRole: "tower_controller", MinPriority: 4, MaxUnits: 20, MinimumLead: 60 * time.Minute, RequiredAttributes: []string{"runway", "flight"}}, now)
}
