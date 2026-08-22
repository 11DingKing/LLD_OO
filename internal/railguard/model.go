package railguard

import (
	"errors"
	"time"
)

var (
	ErrDetectionNotFound = errors.New("rail detection not found")
	ErrAlreadyResolved   = errors.New("rail detection already resolved")
	ErrEscalationClaimed = errors.New("rail escalation already claimed")
)

type Observation struct {
	SensorID   string
	Kind       string
	Confidence float64
	ObservedAt time.Time
}

type Detection struct {
	ID           string
	Section      string
	ObjectClass  string
	Status       string
	Risk         int
	Version      int64
	FirstSeenAt  time.Time
	LastSeenAt   time.Time
	Observations []Observation
}

type Escalation struct {
	DetectionID string
	Team        string
	Status      string
	Attempts    int
	LeaseOwner  string
	ClaimToken  string
	LeaseUntil  time.Time
	LastError   string
}

type DetectionInput struct {
	ID          string
	Section     string
	ObjectClass string
	Risk        int
	Signals     []Observation
}

func (input DetectionInput) Validate() error {
	if input.ID == "" || input.Section == "" || input.ObjectClass == "" {
		return errors.New("detection identity, section and class are required")
	}
	if input.Risk < 1 || input.Risk > 100 || len(input.Signals) < 2 {
		return errors.New("detection requires risk and at least two sensor signals")
	}
	seen := make(map[string]struct{}, len(input.Signals))
	for _, signal := range input.Signals {
		if signal.SensorID == "" || signal.Confidence <= 0 || signal.Confidence > 1 || signal.ObservedAt.IsZero() {
			return errors.New("invalid sensor observation")
		}
		if _, exists := seen[signal.SensorID]; exists {
			return errors.New("duplicate sensor observation")
		}
		seen[signal.SensorID] = struct{}{}
	}
	return nil
}
