package railhandover

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "consist", RequiredRole: "rail_dispatcher", MinPriority: 3, MaxUnits: 120, MinimumLead: 45 * time.Minute, RequiredAttributes: []string{"locomotive", "crew"}}, now)
}
