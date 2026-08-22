package telemetryforward

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "telemetry", RequiredRole: "monitoring_operator", MinPriority: 1, MaxUnits: 2000, MinimumLead: 1 * time.Minute, RequiredAttributes: []string{"vehicle", "stream"}}, now)
}
