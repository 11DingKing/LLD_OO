package deadline

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrDeadline = errors.New("deadline operation failed")

type DeadlineController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *DeadlineController {
	return &DeadlineController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Submit applies the operational invariant for context deadline must stop the dispatch acknowledgement.
func (c *DeadlineController) Submit(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrDeadline)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrDeadline)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrDeadline)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "deadline", c.value), nil
}

func (c *DeadlineController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *DeadlineController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *DeadlineController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
