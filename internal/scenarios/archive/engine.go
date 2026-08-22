package archive

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrArchive = errors.New("archive operation failed")

type ArchiveController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *ArchiveController {
	return &ArchiveController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Write applies the operational invariant for archive writers report close errors.
func (c *ArchiveController) Write(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer func() {
		if key != "" {
			c.mu.Unlock()
		}
	}()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrArchive)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrArchive)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrArchive)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "archive", c.value), nil
}

func (c *ArchiveController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *ArchiveController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *ArchiveController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
