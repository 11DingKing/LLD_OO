package escortassignment

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrOwned = errors.New("押运任务分配 already owned")

type Registry struct {
	mu           sync.Mutex
	owners       map[string]string
	beforeCommit func()
}

func New() *Registry                            { return &Registry{owners: make(map[string]string)} }
func (r *Registry) SetBeforeCommit(hook func()) { r.mu.Lock(); r.beforeCommit = hook; r.mu.Unlock() }
func (r *Registry) Claim(ctx context.Context, id, owner string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if current := r.owners[id]; current != "" {
		return fmt.Errorf("%w: %s", ErrOwned, current)
	}
	if r.beforeCommit != nil {
		r.beforeCommit()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.owners[id] = owner
	return nil
}
func (r *Registry) Owner(id string) string { r.mu.Lock(); defer r.mu.Unlock(); return r.owners[id] }
