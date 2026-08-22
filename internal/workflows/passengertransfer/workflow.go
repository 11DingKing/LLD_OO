package passengertransfer

import (
	"context"
	"errors"
)

var ErrBatchRejected = errors.New("batch rejected")

type Change struct{ ID, Expected, Next string }
type Repository interface {
	Seed(context.Context, string, string) error
	State(context.Context, string) (string, error)
	ApplyBatch(context.Context, []Change) error
	ApplyOne(context.Context, Change) error
	Close() error
}
type Planner struct{ repository Repository }

func New() (*Planner, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Planner{repository: repository}, nil
}
func NewWithRepository(repository Repository) *Planner { return &Planner{repository: repository} }
func (p *Planner) Close() error                        { return p.repository.Close() }
func (p *Planner) Seed(ctx context.Context, id, state string) error {
	return p.repository.Seed(ctx, id, state)
}
func (p *Planner) State(ctx context.Context, id string) (string, error) {
	return p.repository.State(ctx, id)
}
func (p *Planner) Apply(ctx context.Context, changes []Change) error {
	if len(changes) == 0 {
		return ErrBatchRejected
	}
	for _, change := range changes {
		if err := p.repository.ApplyOne(ctx, change); err != nil {
			return errors.Join(ErrBatchRejected, err)
		}
	}
	return nil
}
