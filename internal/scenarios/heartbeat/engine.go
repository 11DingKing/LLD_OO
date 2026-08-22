package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrHeartbeat = errors.New("heartbeat operation failed")

type HeartbeatController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *HeartbeatController {
	return &HeartbeatController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Wait applies the operational invariant for heartbeat waits honor caller cancellation.
func (c *HeartbeatController) Wait(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrHeartbeat)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrHeartbeat)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrHeartbeat)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "heartbeat", c.value), nil
}

func (c *HeartbeatController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *HeartbeatController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *HeartbeatController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
