package multimodal

import (
	"errors"
	"time"
)

var (
	ErrJourneyMissing      = errors.New("multimodal journey not found")
	ErrCapacityUnavailable = errors.New("journey leg capacity unavailable")
	ErrJourneyConflict     = errors.New("multimodal journey state conflict")
	ErrConnectionWindow    = errors.New("connection is outside confirmation window")
)

type Leg struct {
	ID          string
	Mode        string
	Operator    string
	Origin      string
	Destination string
	DepartureAt time.Time
	ArrivalAt   time.Time
	Capacity    int
	Reserved    int
	Version     int64
}

type Journey struct {
	ID          string
	PassengerID string
	Status      string
	PartySize   int
	CurrentLeg  int
	Version     int64
	CreatedAt   time.Time
	CancelledAt time.Time
}

type JourneyLeg struct {
	JourneyID    string
	LegID        string
	Sequence     int
	Status       string
	HoldStatus   string
	BoardedAt    time.Time
	ArrivedAt    time.Time
	ConnectionBy time.Time
}

type PlanRequest struct {
	Journey     Journey
	LegIDs      []string
	RequestID   string
	RequestedAt time.Time
}

type ConnectionRequest struct {
	JourneyID       string
	ArrivedLegID    string
	NextLegID       string
	ArrivalTime     time.Time
	ExpectedVersion int64
}

func (r PlanRequest) Validate() error {
	if r.Journey.ID == "" || r.Journey.PassengerID == "" || r.Journey.PartySize < 1 || r.RequestID == "" || len(r.LegIDs) < 2 {
		return errors.New("journey, passenger, party, request and at least two legs are required")
	}
	seen := make(map[string]struct{}, len(r.LegIDs))
	for _, legID := range r.LegIDs {
		if legID == "" {
			return errors.New("journey leg id is required")
		}
		if _, exists := seen[legID]; exists {
			return errors.New("journey contains a duplicate leg")
		}
		seen[legID] = struct{}{}
	}
	return nil
}

func (l Leg) Validate() error {
	if l.ID == "" || l.Mode == "" || l.Operator == "" || l.Origin == "" || l.Destination == "" || l.Origin == l.Destination {
		return errors.New("valid leg identity and route are required")
	}
	if !l.ArrivalAt.After(l.DepartureAt) || l.Capacity < 1 {
		return errors.New("valid leg schedule and capacity are required")
	}
	return nil
}
