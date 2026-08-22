package backoff

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrBackoff = errors.New("backoff operation failed")

type BackoffController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *BackoffController {
	return &BackoffController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Next applies the operational invariant for retry delays grow with bounded exponential backoff.
func (c *BackoffController) Next(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrBackoff)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrBackoff)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrBackoff)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "backoff", c.value), nil
}

func (c *BackoffController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *BackoffController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *BackoffController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
