package publish

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrPublish = errors.New("publish operation failed")

type PublishController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *PublishController {
	return &PublishController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Advance applies the operational invariant for a plan may only advance through legal states.
func (c *PublishController) Advance(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrPublish)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrPublish)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrPublish)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "publish", c.value), nil
}

func (c *PublishController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *PublishController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *PublishController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
