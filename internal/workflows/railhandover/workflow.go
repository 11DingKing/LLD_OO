package railhandover

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrRejected = errors.New("铁路交接 rejected")

type Auditor interface {
	Record(context.Context, string) error
}
type State struct {
	Status  string
	Owner   string
	History []string
}
type Coordinator struct {
	mu    sync.Mutex
	state map[string]State
	audit Auditor
}

func New(a Auditor) *Coordinator { return &Coordinator{state: make(map[string]State), audit: a} }
func (c *Coordinator) Seed(id, owner string) {
	c.mu.Lock()
	c.state[id] = State{Status: "reserved", Owner: owner, History: []string{"reserved"}}
	c.mu.Unlock()
}
func (c *Coordinator) Confirm(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.state[id]
	if !ok || current.Status != "reserved" {
		return fmt.Errorf("%w: state", ErrRejected)
	}
	staged := current
	staged.Status = "confirmed"
	staged.History = append(append([]string(nil), current.History...), "confirmed")
	if err := c.audit.Record(ctx, id); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrRejected, err)
	}
	c.state[id] = staged
	return nil
}
func (c *Coordinator) Get(id string) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.state[id]
	s.History = append([]string(nil), s.History...)
	return s
}
