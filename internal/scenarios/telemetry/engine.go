package telemetry

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrTelemetry = errors.New("telemetry operation failed")

type TelemetryController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *TelemetryController {
	return &TelemetryController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Read applies the operational invariant for missing telemetry must return a typed error.
func (c *TelemetryController) Read(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrTelemetry)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrTelemetry)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrTelemetry)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "telemetry", c.value), nil
}

func (c *TelemetryController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *TelemetryController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *TelemetryController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
