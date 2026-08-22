package retry

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrRetry = errors.New("retry operation failed")

type RetryController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *RetryController {
	return &RetryController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Run applies the operational invariant for cancelled work must stop retrying.
func (c *RetryController) Run(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrRetry)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrRetry)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrRetry)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "retry", c.value), nil
}

func (c *RetryController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *RetryController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *RetryController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
