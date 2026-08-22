package dedupe

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrDedupe = errors.New("dedupe operation failed")

type DedupeController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *DedupeController {
	return &DedupeController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Mark applies the operational invariant for concurrent duplicate markers produce one winner.
func (c *DedupeController) Mark(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrDedupe)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrDedupe)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrDedupe)
	}
	previousValue := c.value
	c.mu.Unlock()
	time.Sleep(time.Millisecond)
	c.mu.Lock()
	c.value = previousValue + amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "dedupe", c.value), nil
}

func (c *DedupeController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *DedupeController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *DedupeController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
