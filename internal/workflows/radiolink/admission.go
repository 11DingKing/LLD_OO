package radiolink

import (
	"github.com/11DingKing/LLD_OO/internal/admission"
	"time"
)

func AdmissionPolicy(now func() time.Time) (admission.Policy, error) {
	return admission.New(admission.Config{IDPrefix: "radio", RequiredRole: "train_controller", MinPriority: 4, MaxUnits: 16, MinimumLead: 1 * time.Minute, RequiredAttributes: []string{"channel", "train"}}, now)
}
