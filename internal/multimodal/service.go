package multimodal

import (
	"context"
	"errors"
	"fmt"
)

type OperatorGateway interface {
	ConfirmBoarding(context.Context, string, string) error
	ReportArrival(context.Context, string, string) error
}

type Service struct {
	store   *Store
	gateway OperatorGateway
}

func NewService(store *Store, gateway OperatorGateway) (*Service, error) {
	if store == nil || gateway == nil {
		return nil, errors.New("multimodal dependencies are required")
	}
	return &Service{store: store, gateway: gateway}, nil
}

func (s *Service) Board(ctx context.Context, journeyID, legID string, expectedVersion int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.gateway.ConfirmBoarding(ctx, journeyID, legID); err != nil {
		return fmt.Errorf("confirm operator boarding: %w", err)
	}
	if err := s.store.Board(ctx, journeyID, legID, expectedVersion, s.store.now()); err != nil {
		return fmt.Errorf("persist journey boarding: %w", err)
	}
	return nil
}

func (s *Service) Connect(ctx context.Context, request ConnectionRequest) error {
	if err := s.gateway.ReportArrival(ctx, request.JourneyID, request.ArrivedLegID); err != nil {
		return fmt.Errorf("report operator arrival: %w", err)
	}
	if err := s.store.ConfirmConnection(ctx, request); err != nil {
		return fmt.Errorf("confirm multimodal connection: %w", err)
	}
	return nil
}
