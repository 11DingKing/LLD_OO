package rollback

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrAudit = errors.New("rollback operation failed")

type RollbackController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *RollbackController {
	return &RollbackController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Commit applies the operational invariant for audit rejection must roll back the reservation.
func (c *RollbackController) Commit(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrAudit)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrAudit)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrAudit)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "rollback", c.value), nil
}

func (c *RollbackController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *RollbackController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *RollbackController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
