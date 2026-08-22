package parcelroute

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "route", RequiredRole: "sort_supervisor", MinPriority: 1, MaxUnits: 200, MinimumLead: 10 * time.Minute, RequiredAttributes: []string{"hub", "lane"}}, now)
}
