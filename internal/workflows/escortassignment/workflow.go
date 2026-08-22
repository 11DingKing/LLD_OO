package escortassignment

import (
	"context"
	"errors"
	"sync"
)

var ErrAlreadyClaimed = errors.New("item already claimed")

type Repository interface {
	Claim(context.Context, string, string) error
	Owner(context.Context, string) (string, error)
	SetOwner(context.Context, string, string) error
	Close() error
}
type Registry struct {
	repository   Repository
	hookMu       sync.RWMutex
	beforeCommit func()
}

func New() (*Registry, error) {
	repository, err := openRepository()
	if err != nil {
		return nil, err
	}
	return &Registry{repository: repository}, nil
}
func NewWithRepository(repository Repository) *Registry { return &Registry{repository: repository} }
func (r *Registry) Close() error                        { return r.repository.Close() }
func (r *Registry) SetBeforeCommitHook(hook func()) {
	r.hookMu.Lock()
	r.beforeCommit = hook
	r.hookMu.Unlock()
}
func (r *Registry) notifyBeforeCommit() {
	r.hookMu.RLock()
	hook := r.beforeCommit
	r.hookMu.RUnlock()
	if hook != nil {
		hook()
	}
}
func (r *Registry) Claim(ctx context.Context, id, owner string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := r.repository.Owner(ctx, id)
	if err != nil {
		return err
	}
	if current != "" {
		return ErrAlreadyClaimed
	}
	r.notifyBeforeCommit()
	if err := r.repository.SetOwner(ctx, id, owner); err != nil {
		return errors.Join(ErrAlreadyClaimed, err)
	}
	return nil
}
func (r *Registry) Owner(ctx context.Context, id string) (string, error) {
	return r.repository.Owner(ctx, id)
}
