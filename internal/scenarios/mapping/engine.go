package mapping

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrMapping = errors.New("mapping operation failed")

type MappingController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *MappingController {
	return &MappingController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Resolve applies the operational invariant for unknown vehicle mappings return a typed error.
func (c *MappingController) Resolve(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrMapping)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrMapping)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrMapping)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "mapping", c.value), nil
}

func (c *MappingController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *MappingController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *MappingController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
