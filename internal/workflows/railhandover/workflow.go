package railhandover

import (
	"context"
	"errors"
	"fmt"
)

var ErrRejected = errors.New("列车交接被拒绝")

type Auditor interface {
	Record(context.Context, string) error
}
type Repository interface {
	Seed(context.Context, string, string) error
	Get(context.Context, string) (State, error)
	Confirm(context.Context, string) error
	StageConfirmation(context.Context, string) error
	Close() error
}
type Coordinator struct {
	repository Repository
	audit      Auditor
}

func New(audit Auditor) (*Coordinator, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Coordinator{repository: repository, audit: audit}, nil
}
func NewWithRepository(repository Repository, audit Auditor) *Coordinator {
	return &Coordinator{repository: repository, audit: audit}
}
func (c *Coordinator) Close() error { return c.repository.Close() }
func (c *Coordinator) Seed(ctx context.Context, id, owner string) error {
	return c.repository.Seed(ctx, id, owner)
}
func (c *Coordinator) Get(ctx context.Context, id string) (State, error) {
	return c.repository.Get(ctx, id)
}
func (c *Coordinator) Confirm(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.repository.StageConfirmation(ctx, id); err != nil {
		return fmt.Errorf("%w: stage: %v", ErrRejected, err)
	}
	if err := c.audit.Record(ctx, id); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrRejected, err)
	}
	return nil
}

type AuditFunc func(context.Context, string) error

func (f AuditFunc) Record(ctx context.Context, id string) error { return f(ctx, id) }
