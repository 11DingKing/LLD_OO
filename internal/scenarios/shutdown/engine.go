package shutdown

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrShutdown = errors.New("shutdown operation failed")

type ShutdownController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *ShutdownController {
	return &ShutdownController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Drain applies the operational invariant for shutdown waits for active operations or reports cancellation.
func (c *ShutdownController) Drain(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrShutdown)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrShutdown)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrShutdown)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "shutdown", c.value), nil
}

func (c *ShutdownController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *ShutdownController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *ShutdownController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
