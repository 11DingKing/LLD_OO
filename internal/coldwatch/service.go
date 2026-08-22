package coldwatch

import (
	"context"
	"errors"
	"fmt"
)

type SignatureVerifier interface {
	Verify(context.Context, Reading) error
}

type IncidentPublisher interface {
	Opened(context.Context, Shipment, Excursion) error
	Recovered(context.Context, Shipment, Excursion) error
}

type Service struct {
	store     *Store
	verifier  SignatureVerifier
	publisher IncidentPublisher
}

func NewService(store *Store, verifier SignatureVerifier, publisher IncidentPublisher) (*Service, error) {
	if store == nil || verifier == nil || publisher == nil {
		return nil, errors.New("cold watch dependencies are required")
	}
	return &Service{store: store, verifier: verifier, publisher: publisher}, nil
}

func (s *Service) Ingest(ctx context.Context, reading Reading) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.verifier.Verify(ctx, reading); err != nil {
		return fmt.Errorf("verify cold sensor reading: %w", err)
	}
	excursion, err := s.store.RecordReading(ctx, reading)
	if err != nil {
		return fmt.Errorf("record cold sensor reading: %w", err)
	}
	if excursion.ID == 0 {
		return nil
	}
	shipment, err := s.store.Shipment(ctx, reading.ShipmentID)
	if err != nil {
		return err
	}
	if excursion.Status == "open" && excursion.ReadingCount == 1 {
		if err := s.publisher.Opened(ctx, shipment, excursion); err != nil {
			return fmt.Errorf("publish cold excursion: %w", err)
		}
	}
	if excursion.Status == "recovered" {
		if err := s.publisher.Recovered(ctx, shipment, excursion); err != nil {
			return fmt.Errorf("publish cold recovery: %w", err)
		}
	}
	return nil
}

func (s *Service) Transfer(ctx context.Context, request TransferRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.store.Transfer(ctx, request); err != nil {
		return fmt.Errorf("transfer cold custody: %w", err)
	}
	return nil
}
