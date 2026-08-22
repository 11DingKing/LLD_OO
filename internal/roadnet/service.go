package roadnet

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Notifier interface {
	Send(context.Context, Alert, Delivery) error
}

type LampController interface {
	Apply(context.Context, LampCommand) error
}

type Service struct {
	store    *Store
	notifier Notifier
	lamps    LampController
}

func NewService(store *Store, notifier Notifier, lamps LampController) *Service {
	return &Service{store: store, notifier: notifier, lamps: lamps}
}

func (s *Service) Publish(ctx context.Context, request PublishRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.store.Publish(ctx, request); err != nil {
		return fmt.Errorf("publish road alert: %w", err)
	}
	return nil
}

func (s *Service) Deliver(ctx context.Context, alertID, channel, recipient string) error {
	alert, err := s.store.Alert(ctx, alertID)
	if err != nil {
		return err
	}
	if alert.Status != "active" || !alert.ExpiresAt.After(time.Now().UTC()) {
		return ErrAlertConflict
	}
	target, err := s.store.ClaimDelivery(ctx, alertID, channel, recipient, time.Minute)
	if err != nil {
		return err
	}
	deliveryErr := s.notifier.Send(ctx, alert, target)
	if err := s.store.RecordDelivery(ctx, alertID, channel, recipient, target.ClaimToken, deliveryErr); err != nil {
		return errors.Join(deliveryErr, err)
	}
	if deliveryErr != nil {
		return fmt.Errorf("deliver road alert: %w", deliveryErr)
	}
	return nil
}

func (s *Service) ApplyLamp(ctx context.Context, command LampCommand) error {
	if err := s.lamps.Apply(ctx, command); err != nil {
		return fmt.Errorf("apply lamp command: %w", err)
	}
	if err := s.store.ApplyLamp(ctx, command.AlertID, command.LampID); err != nil {
		return fmt.Errorf("persist lamp acknowledgement: %w", err)
	}
	return nil
}

func (s *Service) Resolve(ctx context.Context, alertID string, expectedVersion int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.store.Resolve(ctx, alertID, expectedVersion)
}
