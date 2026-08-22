package platformslot

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "platform", RequiredRole: "station_controller", MinPriority: 4, MaxUnits: 20, MinimumLead: 5 * time.Minute, RequiredAttributes: []string{"train", "platform"}}, now)
}
