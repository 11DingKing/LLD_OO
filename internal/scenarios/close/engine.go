package close

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrFlush = errors.New("close operation failed")

type CloseController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *CloseController {
	return &CloseController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Flush applies the operational invariant for flush failures must be returned to the caller.
func (c *CloseController) Flush(ctx context.Context, key string, amount int) (string, error) {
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
		return "", fmt.Errorf("%w: empty key", ErrFlush)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrFlush)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrFlush)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "close", c.value), nil
}

func (c *CloseController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *CloseController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *CloseController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
