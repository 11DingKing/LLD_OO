package coldwatch

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrShipmentMissing = errors.New("cold shipment not found")
	ErrCustodyConflict = errors.New("cold shipment custody conflict")
	ErrExcursionOpen   = errors.New("temperature excursion requires disposition")
	ErrReadingRejected = errors.New("temperature reading rejected")
)

type Shipment struct {
	ID                  string
	ContainerID         string
	Status              string
	Custodian           string
	MinTemperature      float64
	MaxTemperature      float64
	Version             int64
	LastReadingAt       time.Time
	LastTemperature     float64
	ConsecutiveBreaches int
	CreatedAt           time.Time
}

type CustodyEvent struct {
	ID              int64
	ShipmentID      string
	FromCustodian   string
	ToCustodian     string
	Actor           string
	Reason          string
	TransferredAt   time.Time
	ShipmentVersion int64
}

type Reading struct {
	ID          string
	ShipmentID  string
	SensorID    string
	Temperature float64
	ObservedAt  time.Time
	ReceivedAt  time.Time
	Signature   string
}

type Excursion struct {
	ID              int64
	ShipmentID      string
	Status          string
	OpenedAt        time.Time
	RecoveredAt     time.Time
	DisposedAt      time.Time
	PeakTemperature float64
	ReadingCount    int
	Disposition     string
	Actor           string
}

type RegisterRequest struct {
	Shipment Shipment
	Actor    string
}

type TransferRequest struct {
	ShipmentID      string
	FromCustodian   string
	ToCustodian     string
	Actor           string
	Reason          string
	ExpectedVersion int64
	EffectiveAt     time.Time
}

func (r RegisterRequest) Validate() error {
	s := r.Shipment
	if s.ID == "" || s.ContainerID == "" || s.Custodian == "" || r.Actor == "" {
		return errors.New("shipment, container, custodian and actor are required")
	}
	if s.MinTemperature >= s.MaxTemperature {
		return errors.New("temperature range is invalid")
	}
	if s.MaxTemperature-s.MinTemperature < 0.5 {
		return errors.New("temperature range is too narrow")
	}
	return nil
}

func (r Reading) Validate(now time.Time) error {
	if r.ID == "" || r.ShipmentID == "" || r.SensorID == "" || r.Signature == "" {
		return ErrReadingRejected
	}
	if r.ObservedAt.IsZero() || r.ObservedAt.After(now.Add(2*time.Minute)) {
		return fmt.Errorf("%w: observation time is invalid", ErrReadingRejected)
	}
	if now.Sub(r.ObservedAt) > 24*time.Hour || r.Temperature < -100 || r.Temperature > 100 {
		return fmt.Errorf("%w: observation is outside accepted bounds", ErrReadingRejected)
	}
	return nil
}
