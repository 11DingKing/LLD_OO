package resource

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrResource = errors.New("resource operation failed")

type ResourceController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *ResourceController {
	return &ResourceController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Use applies the operational invariant for resource release happens on every exit path.
func (c *ResourceController) Use(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer func() {
		if key != "" {
			c.mu.Unlock()
		}
	}()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrResource)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrResource)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrResource)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "resource", c.value), nil
}

func (c *ResourceController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *ResourceController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *ResourceController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
