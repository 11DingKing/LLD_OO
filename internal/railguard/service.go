package railguard

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Regulator interface {
	Notify(context.Context, Detection, Escalation) error
}

type Service struct {
	store     *Store
	regulator Regulator
	leaseFor  time.Duration
}

func NewService(store *Store, regulator Regulator, leaseFor time.Duration) (*Service, error) {
	if store == nil || regulator == nil || leaseFor <= 0 {
		return nil, errors.New("store, regulator and lease duration are required")
	}
	return &Service{store: store, regulator: regulator, leaseFor: leaseFor}, nil
}

func (s *Service) Register(ctx context.Context, input DetectionInput, team string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.store.CreateDetection(ctx, input, team); err != nil {
		return fmt.Errorf("register fused rail detection: %w", err)
	}
	return nil
}

func (s *Service) Dispatch(ctx context.Context, detectionID, worker string) error {
	escalation, err := s.store.ClaimEscalation(ctx, detectionID, worker, s.leaseFor)
	if err != nil {
		return err
	}
	detection, err := s.store.Detection(ctx, detectionID)
	if err != nil {
		_ = s.store.FinishEscalation(context.WithoutCancel(ctx), detectionID, worker, escalation.ClaimToken, err)
		return err
	}
	sendErr := s.regulator.Notify(ctx, detection, escalation)
	finishCtx := ctx
	if ctx.Err() != nil {
		finishCtx = context.WithoutCancel(ctx)
	}
	if err := s.store.FinishEscalation(finishCtx, detectionID, worker, escalation.ClaimToken, sendErr); err != nil {
		return errors.Join(sendErr, err)
	}
	if sendErr != nil {
		return fmt.Errorf("notify rail regulator: %w", sendErr)
	}
	return nil
}

func (s *Service) Resolve(ctx context.Context, detectionID string, version int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.store.Resolve(ctx, detectionID, version)
}
