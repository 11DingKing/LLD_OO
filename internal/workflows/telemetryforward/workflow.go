package telemetryforward

import (
	"context"
	"errors"
	"fmt"
)

var ErrDelivery = errors.New("delivery failed")

type Sink interface {
	Deliver(context.Context, string) error
}
type Repository interface {
	RecordFailure(context.Context, string, error) error
	RecordSuccess(context.Context, string) error
	Status(context.Context, string) (string, error)
	ReceiptCount(context.Context) (int, error)
	Close() error
}
type Pipeline struct {
	repository Repository
	sink       Sink
}

func New(sink Sink) (*Pipeline, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Pipeline{repository: repository, sink: sink}, nil
}
func NewWithRepository(repository Repository, sink Sink) *Pipeline {
	return &Pipeline{repository: repository, sink: sink}
}
func (p *Pipeline) Close() error { return p.repository.Close() }
func (p *Pipeline) Submit(ctx context.Context, id string) error {
	if err := p.sink.Deliver(ctx, id); err != nil {
		if recordErr := p.repository.RecordFailure(ctx, id, err); recordErr != nil {
			return fmt.Errorf("%w: downstream=%v persistence=%v", ErrDelivery, err, recordErr)
		}
		return fmt.Errorf("%w: %v", ErrDelivery, err)
	}
	if err := p.repository.RecordSuccess(ctx, id); err != nil {
		return fmt.Errorf("record delivery success: %w", err)
	}
	return nil
}
func (p *Pipeline) Status(ctx context.Context, id string) (string, error) {
	return p.repository.Status(ctx, id)
}
func (p *Pipeline) ReceiptCount(ctx context.Context) (int, error) {
	return p.repository.ReceiptCount(ctx)
}
