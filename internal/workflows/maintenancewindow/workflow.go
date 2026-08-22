package maintenancewindow

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrBatch = errors.New("养护窗口 batch rejected")

type Change struct{ ID, From, To string }
type Planner struct {
	mu     sync.Mutex
	states map[string]string
}

func New() *Planner                      { return &Planner{states: make(map[string]string)} }
func (p *Planner) Seed(id, state string) { p.mu.Lock(); p.states[id] = state; p.mu.Unlock() }
func (p *Planner) Apply(ctx context.Context, changes []Change) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	staged := make(map[string]string, len(p.states))
	for k, v := range p.states {
		staged[k] = v
	}
	for _, change := range changes {
		if staged[change.ID] != change.From {
			return fmt.Errorf("%w: %s expected %s", ErrBatch, change.ID, change.From)
		}
		staged[change.ID] = change.To
	}
	p.states = staged
	return nil
}
func (p *Planner) State(id string) string { p.mu.Lock(); defer p.mu.Unlock(); return p.states[id] }
