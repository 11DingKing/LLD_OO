package portcoord

import (
	"context"
	"errors"
	"fmt"
)

type ArrivalVerifier interface {
	VerifyArrival(context.Context, VesselCall) error
}
type DeparturePublisher interface {
	PublishDeparture(context.Context, VesselCall) error
}
type Service struct {
	store      *Store
	arrivals   ArrivalVerifier
	departures DeparturePublisher
}

func NewService(store *Store, arrivals ArrivalVerifier, departures DeparturePublisher) (*Service, error) {
	if store == nil || arrivals == nil || departures == nil {
		return nil, errors.New("port dependencies are required")
	}
	return &Service{store: store, arrivals: arrivals, departures: departures}, nil
}
func (s *Service) Plan(ctx context.Context, request PlanRequest) (VesselCall, error) {
	if err := ctx.Err(); err != nil {
		return VesselCall{}, err
	}
	call, err := s.store.PlanCall(ctx, request)
	if err != nil {
		return VesselCall{}, fmt.Errorf("plan vessel call: %w", err)
	}
	return call, nil
}
func (s *Service) ConfirmArrival(ctx context.Context, id string) error {
	call, err := s.store.Call(ctx, id)
	if err != nil {
		return err
	}
	if err := s.arrivals.VerifyArrival(ctx, call); err != nil {
		return fmt.Errorf("verify vessel arrival: %w", err)
	}
	return s.store.Arrive(ctx, id, call.Version)
}
func (s *Service) CompleteAndDepart(ctx context.Context, id string) error {
	call, err := s.store.Call(ctx, id)
	if err != nil {
		return err
	}
	if err := s.departures.PublishDeparture(ctx, call); err != nil {
		return fmt.Errorf("publish vessel departure: %w", err)
	}
	if err := s.store.Depart(ctx, id, call.Version); err != nil {
		return fmt.Errorf("persist vessel departure: %w", err)
	}
	return nil
}
