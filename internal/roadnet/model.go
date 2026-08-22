package roadnet

import (
	"errors"
	"time"
)

var (
	ErrAlertNotFound   = errors.New("road alert not found")
	ErrAlertConflict   = errors.New("road alert state conflict")
	ErrDeliveryMissing = errors.New("road alert delivery missing")
)

type Severity string

const (
	SeverityAdvisory Severity = "advisory"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Alert struct {
	ID          string
	Corridor    string
	Kind        string
	Severity    Severity
	Status      string
	Message     string
	Version     int64
	EffectiveAt time.Time
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

type Delivery struct {
	AlertID      string
	Channel      string
	Recipient    string
	Status       string
	ClaimToken   string
	Attempts     int
	Acknowledged time.Time
	ClaimedUntil time.Time
	LastError    string
}

type LampCommand struct {
	AlertID   string
	LampID    string
	Pattern   string
	Status    string
	IssuedAt  time.Time
	AppliedAt time.Time
}

type PublishRequest struct {
	Alert      Alert
	Deliveries []Delivery
	Lamps      []LampCommand
}

func (r PublishRequest) Validate(now time.Time) error {
	if r.Alert.ID == "" || r.Alert.Corridor == "" || r.Alert.Kind == "" || r.Alert.Message == "" {
		return errors.New("alert identity, corridor, kind and message are required")
	}
	if r.Alert.Severity != SeverityAdvisory && r.Alert.Severity != SeverityWarning && r.Alert.Severity != SeverityCritical {
		return errors.New("unsupported alert severity")
	}
	if !r.Alert.ExpiresAt.After(r.Alert.EffectiveAt) || !r.Alert.ExpiresAt.After(now) {
		return errors.New("alert expiry must follow effective time and current time")
	}
	if len(r.Deliveries) == 0 || len(r.Lamps) == 0 {
		return errors.New("alert requires delivery and lamp targets")
	}
	seen := make(map[string]struct{}, len(r.Deliveries))
	for _, delivery := range r.Deliveries {
		key := delivery.Channel + "\x00" + delivery.Recipient
		if delivery.Channel == "" || delivery.Recipient == "" {
			return errors.New("delivery channel and recipient are required")
		}
		if _, exists := seen[key]; exists {
			return errors.New("duplicate delivery target")
		}
		seen[key] = struct{}{}
	}
	return nil
}
