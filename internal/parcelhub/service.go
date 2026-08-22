package parcelhub

import (
	"context"
	"errors"
	"fmt"
)

type Router interface {
	Route(context.Context, Parcel) (RouteDecision, error)
}
type Service struct {
	store       *Store
	router      Router
	maxAttempts int
}

func NewService(store *Store, router Router, maxAttempts int) (*Service, error) {
	if store == nil || router == nil || maxAttempts < 1 {
		return nil, errors.New("parcel service dependencies invalid")
	}
	return &Service{store: store, router: router, maxAttempts: maxAttempts}, nil
}
func (s *Service) ProcessNext(ctx context.Context, batchID string) error {
	parcel, err := s.store.Next(ctx, batchID)
	if err != nil {
		return err
	}
	decision, routeErr := s.router.Route(ctx, parcel)
	if routeErr != nil && parcel.Attempts+1 >= s.maxAttempts {
		decision.Retryable = false
	}
	if err := s.store.RecordDecision(ctx, parcel.ID, parcel.ClaimToken, decision, routeErr); err != nil {
		return errors.Join(routeErr, err)
	}
	if routeErr != nil {
		return fmt.Errorf("route parcel %s: %w", parcel.ID, routeErr)
	}
	return nil
}
func (s *Service) Finish(ctx context.Context, batchID, owner string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.store.Complete(ctx, batchID, owner)
}
