package parcelhub

import (
	"errors"
	"time"
)

var (
	ErrBatchMissing  = errors.New("parcel batch not found")
	ErrLaneBusy      = errors.New("sorting lane busy")
	ErrRouteConflict = errors.New("parcel route conflict")
)

type Batch struct {
	ID, Hub, Status, Lane, Owner          string
	ParcelCount, RoutedCount, FailedCount int
	Version                               int64
	CreatedAt, CompletedAt                time.Time
}
type Parcel struct {
	ID, BatchID, PostalCode, Service, Status, Route, ClaimToken, LastError string
	Attempts                                                               int
	ClaimedUntil                                                           time.Time
}
type RouteDecision struct {
	Route     string
	Retryable bool
}
type Intake struct {
	Batch   Batch
	Parcels []Parcel
	Lane    string
}

func (i Intake) Validate() error {
	if i.Batch.ID == "" || i.Batch.Hub == "" || i.Lane == "" || len(i.Parcels) == 0 {
		return errors.New("batch, hub, lane and parcels are required")
	}
	seen := make(map[string]struct{}, len(i.Parcels))
	for _, p := range i.Parcels {
		if p.ID == "" || p.PostalCode == "" || p.Service == "" {
			return errors.New("invalid parcel")
		}
		if _, ok := seen[p.ID]; ok {
			return errors.New("duplicate parcel")
		}
		seen[p.ID] = struct{}{}
	}
	return nil
}
