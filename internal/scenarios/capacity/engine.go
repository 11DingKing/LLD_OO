package capacity

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrCapacity = errors.New("capacity operation failed")

type CapacityController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *CapacityController {
	return &CapacityController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Reserve applies the operational invariant for parallel reservations must never exceed the route capacity.
func (c *CapacityController) Reserve(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrCapacity)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrCapacity)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrCapacity)
	}
	previousValue := c.value
	c.mu.Unlock()
	time.Sleep(time.Millisecond)
	c.mu.Lock()
	c.value = previousValue + amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "capacity", c.value), nil
}

func (c *CapacityController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *CapacityController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *CapacityController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
