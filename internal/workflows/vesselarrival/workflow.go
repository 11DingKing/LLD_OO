package vesselarrival

import (
	"context"
	"errors"
	"fmt"
)

var ErrWaitFailed = errors.New("workflow dependency wait failed")

type Waiter interface {
	Wait(context.Context, string) error
}
type Repository interface {
	MarkCompleted(context.Context, string) error
	Completed(context.Context, string) (bool, error)
	Close() error
}
type Runner struct {
	repository Repository
	waiter     Waiter
}

func New(waiter Waiter) (*Runner, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Runner{repository: repository, waiter: detachedWaiter{inner: waiter}}, nil
}
func NewWithRepository(repository Repository, waiter Waiter) *Runner {
	return &Runner{repository: repository, waiter: detachedWaiter{inner: waiter}}
}
func (r *Runner) Close() error { return r.repository.Close() }
func (r *Runner) Execute(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.waiter.Wait(ctx, id); err != nil {
		return fmt.Errorf("%w: %w", ErrWaitFailed, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.repository.MarkCompleted(ctx, id)
}
func (r *Runner) Completed(ctx context.Context, id string) (bool, error) {
	return r.repository.Completed(ctx, id)
}
