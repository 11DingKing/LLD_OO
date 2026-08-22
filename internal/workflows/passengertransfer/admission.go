package passengertransfer

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "transfer", RequiredRole: "station_dispatcher", MinPriority: 2, MaxUnits: 500, MinimumLead: 10 * time.Minute, RequiredAttributes: []string{"journey", "platform"}}, now)
}
