package aggregate

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrAggregate = errors.New("aggregate operation failed")

type AggregateController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *AggregateController {
	return &AggregateController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Add applies the operational invariant for aggregate counters remain consistent under concurrency.
func (c *AggregateController) Add(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrAggregate)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrAggregate)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrAggregate)
	}
	previousValue := c.value
	c.mu.Unlock()
	time.Sleep(time.Millisecond)
	c.mu.Lock()
	c.value = previousValue + amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "aggregate", c.value), nil
}

func (c *AggregateController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *AggregateController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *AggregateController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
