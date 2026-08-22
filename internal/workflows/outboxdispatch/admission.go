package outboxdispatch

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "event", RequiredRole: "event_dispatcher", MinPriority: 2, MaxUnits: 1000, MinimumLead: 1 * time.Minute, RequiredAttributes: []string{"topic", "partition"}}, now)
}
