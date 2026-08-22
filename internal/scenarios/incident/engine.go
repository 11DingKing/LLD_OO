package incident

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrIncident = errors.New("incident operation failed")

type IncidentController struct {
	mu    sync.Mutex
	state string
	value int
	items []string
	seen  map[string]time.Time
}

func New() *IncidentController {
	return &IncidentController{state: "ready", seen: make(map[string]time.Time), items: []string{"rail", "road", "water", "air", "parcel"}}
}

// Escalate applies the operational invariant for failed escalation must preserve the open incident.
func (c *IncidentController) Escalate(ctx context.Context, key string, amount int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key == "" {
		return "", fmt.Errorf("%w: empty key", ErrIncident)
	}
	if c.seen == nil {
		c.seen = make(map[string]time.Time)
	}
	if previous, ok := c.seen[key]; ok {
		return previous.UTC().Format(time.RFC3339Nano), nil
	}
	if amount < 0 {
		return "", fmt.Errorf("%w: negative amount", ErrIncident)
	}
	if c.state == "closed" {
		return "", fmt.Errorf("%w: closed", ErrIncident)
	}
	c.value += amount
	c.seen[key] = time.Now().UTC()
	return fmt.Sprintf("%s-%d", "incident", c.value), nil
}

func (c *IncidentController) State() string         { c.mu.Lock(); defer c.mu.Unlock(); return c.state }
func (c *IncidentController) SetState(state string) { c.mu.Lock(); c.state = state; c.mu.Unlock() }
func (c *IncidentController) Values() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.items))
	copy(out, c.items)
	return out
}
