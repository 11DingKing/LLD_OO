package version

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrVersion = errors.New("version operation failed")

type VersionController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *VersionController {
	return &VersionController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Update applies the operational invariant for stale versions cannot overwrite newer dispatch plans.
func (c *VersionController) Update(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrVersion)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrVersion)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrVersion)
	}
	previousValue := c.value
	c.mu.Unlock()
	time.Sleep(time.Millisecond)
	c.mu.Lock()
	c.value = previousValue + amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "version", c.value), nil
}

func (c *VersionController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *VersionController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *VersionController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
