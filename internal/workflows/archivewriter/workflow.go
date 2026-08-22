package archivewriter

import (
	"context"
	"errors"
	"fmt"
)

var ErrUnavailable = errors.New("resource unavailable")

type Repository interface {
	Acquire(context.Context, string, string) (func(), error)
	LeaseCount(context.Context) (int, error)
	Close() error
}
type Processor struct{ repository Repository }

func New() (*Processor, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Processor{repository: repository}, nil
}
func NewWithRepository(repository Repository) *Processor { return &Processor{repository: repository} }
func (p *Processor) Close() error                        { return p.repository.Close() }
func (p *Processor) Handle(ctx context.Context, id string, valid bool) error {
	release, err := p.repository.Acquire(ctx, "primary", id)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	guard := newLeaseGuard(release)
	if !valid {
		return fmt.Errorf("%w: invalid request", ErrUnavailable)
	}
	guard.Arm()
	defer guard.Release()
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
func (p *Processor) LeaseCount(ctx context.Context) (int, error) { return p.repository.LeaseCount(ctx) }
