package portcoord

import (
	"errors"
	"time"
)

var (
	ErrVesselNotFound    = errors.New("vessel call not found")
	ErrBerthConflict     = errors.New("berth window conflict")
	ErrInvalidTransition = errors.New("port call transition rejected")
)

type VesselCall struct {
	ID, Vessel, Terminal, Status, Berth string
	ETA, ETD                            time.Time
	DraftMeters                         float64
	Version                             int64
}
type Berth struct {
	ID, Terminal string
	MaxDraft     float64
	Available    bool
}
type CraneJob struct {
	ID, CallID, Crane, Operation, Status string
	Sequence                             int
	StartedAt, CompletedAt               time.Time
}
type PlanRequest struct {
	Call            VesselCall
	PreferredBerths []string
	Jobs            []CraneJob
}

func (r PlanRequest) Validate() error {
	if r.Call.ID == "" || r.Call.Vessel == "" || r.Call.Terminal == "" {
		return errors.New("call identity, vessel and terminal are required")
	}
	if r.Call.ETA.IsZero() || !r.Call.ETD.After(r.Call.ETA) || r.Call.DraftMeters <= 0 {
		return errors.New("invalid vessel window or draft")
	}
	if len(r.PreferredBerths) == 0 || len(r.Jobs) == 0 {
		return errors.New("berth preferences and crane jobs are required")
	}
	seen := make(map[int]struct{}, len(r.Jobs))
	for _, job := range r.Jobs {
		if job.ID == "" || job.Crane == "" || job.Operation == "" || job.Sequence < 1 {
			return errors.New("invalid crane job")
		}
		if _, ok := seen[job.Sequence]; ok {
			return errors.New("duplicate crane sequence")
		}
		seen[job.Sequence] = struct{}{}
	}
	return nil
}
