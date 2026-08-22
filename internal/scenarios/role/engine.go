package role

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrRole = errors.New("role operation failed")

type RoleController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *RoleController {
	return &RoleController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Authorize applies the operational invariant for inactive operators cannot authorize actions.
func (c *RoleController) Authorize(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrRole)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrRole)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrRole)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "role", c.value), nil
}

func (c *RoleController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *RoleController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *RoleController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
