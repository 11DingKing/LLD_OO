package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrWorker = errors.New("worker operation failed")

type WorkerController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *WorkerController {
	return &WorkerController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Stop applies the operational invariant for worker stop must be idempotent.
func (c *WorkerController) Stop(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrWorker)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrWorker)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrWorker)
	}
	previousValue := c.value
	c.mu.Unlock()
	time.Sleep(time.Millisecond)
	c.mu.Lock()
	c.value = previousValue + amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "worker", c.value), nil
}

func (c *WorkerController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *WorkerController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *WorkerController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
