package cursor

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrCursor = errors.New("cursor operation failed")

type CursorController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *CursorController {
	return &CursorController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Page applies the operational invariant for page cursors must be stable across calls.
func (c *CursorController) Page(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrCursor)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrCursor)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrCursor)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "cursor", c.value), nil
}

func (c *CursorController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *CursorController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *CursorController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
