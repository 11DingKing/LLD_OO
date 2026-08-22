package priority

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrPriority = errors.New("priority operation failed")

type PriorityController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *PriorityController {
	return &PriorityController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Choose applies the operational invariant for priority selection preserves urgent incidents.
func (c *PriorityController) Choose(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrPriority)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrPriority)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrPriority)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "priority", c.value), nil
}

func (c *PriorityController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *PriorityController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *PriorityController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
