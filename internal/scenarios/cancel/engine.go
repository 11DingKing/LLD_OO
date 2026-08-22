package cancel

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrCancel = errors.New("cancel operation failed")

type CancelController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *CancelController {
	return &CancelController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Cancel applies the operational invariant for cancellation is persisted before acknowledgement.
func (c *CancelController) Cancel(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrCancel)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrCancel)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrCancel)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "cancel", c.value), nil
}

func (c *CancelController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *CancelController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *CancelController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
