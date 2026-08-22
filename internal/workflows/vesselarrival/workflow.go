package vesselarrival

import (
	"context"
	"fmt"
	"sync"
)

type Waiter interface {
	Wait(context.Context, string) error
}
type Runner struct {
	mu        sync.Mutex
	completed map[string]bool
	waiter    Waiter
}

func New(w Waiter) *Runner { return &Runner{completed: make(map[string]bool), waiter: w} }
func (r *Runner) Execute(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.waiter.Wait(ctx, id); err != nil {
		return fmt.Errorf("船舶到港 wait: %w", err)
	}
	r.mu.Lock()
	r.completed[id] = true
	r.mu.Unlock()
	return nil
}
func (r *Runner) Completed(id string) bool { r.mu.Lock(); defer r.mu.Unlock(); return r.completed[id] }
