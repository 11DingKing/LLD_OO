package signalretry

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "signal", RequiredRole: "network_dispatcher", MinPriority: 5, MaxUnits: 25, MinimumLead: 3 * time.Minute, RequiredAttributes: []string{"block", "aspect"}}, now)
}
