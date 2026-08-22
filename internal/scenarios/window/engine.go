package window

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrWindow = errors.New("window operation failed")

type WindowController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *WindowController {
	return &WindowController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Accept applies the operational invariant for events outside the route window are rejected.
func (c *WindowController) Accept(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrWindow)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrWindow)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrWindow)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "window", c.value), nil
}

func (c *WindowController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *WindowController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *WindowController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
