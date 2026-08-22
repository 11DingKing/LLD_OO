package admission

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalid = errors.New("admission invalid")
	ErrExpired = errors.New("admission expired")
)

type Config struct {
	IDPrefix, RequiredRole string
	MinPriority, MaxUnits  int
	MinimumLead            time.Duration
	RequiredAttributes     []string
}
type Request struct {
	ID, Actor, Role        string
	Priority, Units        int
	ScheduledAt, ExpiresAt time.Time
	Attributes             map[string]string
}
type Decision struct {
	Key, Actor            string
	Priority, Units       int
	ValidFrom, ValidUntil time.Time
	Attributes            map[string]string
}
type Policy struct {
	config Config
	now    func() time.Time
}

func New(config Config, now func() time.Time) (Policy, error) {
	if now == nil {
		now = time.Now
	}
	config.IDPrefix = strings.TrimSpace(config.IDPrefix)
	config.RequiredRole = strings.TrimSpace(config.RequiredRole)
	if config.IDPrefix == "" || config.RequiredRole == "" || config.MinPriority < 1 || config.MinPriority > 5 || config.MaxUnits < 1 || config.MinimumLead < 0 {
		return Policy{}, fmt.Errorf("%w: policy configuration", ErrInvalid)
	}
	seen := map[string]struct{}{}
	required := make([]string, 0, len(config.RequiredAttributes))
	for _, attribute := range config.RequiredAttributes {
		attribute = strings.ToLower(strings.TrimSpace(attribute))
		if attribute == "" {
			return Policy{}, fmt.Errorf("%w: required attribute", ErrInvalid)
		}
		if _, ok := seen[attribute]; ok {
			continue
		}
		seen[attribute] = struct{}{}
		required = append(required, attribute)
	}
	config.RequiredAttributes = required
	return Policy{config: config, now: now}, nil
}
func (p Policy) Evaluate(request Request) (Decision, error) {
	id := strings.TrimSpace(request.ID)
	actor := strings.TrimSpace(request.Actor)
	if id == "" || !strings.HasPrefix(id, p.config.IDPrefix+"-") {
		return Decision{}, fmt.Errorf("%w: id prefix", ErrInvalid)
	}
	if actor == "" || request.Role != p.config.RequiredRole {
		return Decision{}, fmt.Errorf("%w: actor role", ErrInvalid)
	}
	if request.Priority < p.config.MinPriority || request.Priority > 5 {
		return Decision{}, fmt.Errorf("%w: priority", ErrInvalid)
	}
	if request.Units < 1 || request.Units > p.config.MaxUnits {
		return Decision{}, fmt.Errorf("%w: units", ErrInvalid)
	}
	now := p.now().UTC()
	scheduled := request.ScheduledAt.UTC()
	expires := request.ExpiresAt.UTC()
	if scheduled.Before(now.Add(p.config.MinimumLead)) {
		return Decision{}, fmt.Errorf("%w: lead time", ErrInvalid)
	}
	if !expires.After(scheduled) || !expires.After(now) {
		return Decision{}, fmt.Errorf("%w: validity window", ErrExpired)
	}
	attributes := make(map[string]string, len(request.Attributes))
	for key, value := range request.Attributes {
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			return Decision{}, fmt.Errorf("%w: blank attribute", ErrInvalid)
		}
		attributes[key] = value
	}
	for _, required := range p.config.RequiredAttributes {
		if attributes[required] == "" {
			return Decision{}, fmt.Errorf("%w: missing %s", ErrInvalid, required)
		}
	}
	return Decision{Key: id, Actor: actor, Priority: request.Priority, Units: request.Units, ValidFrom: scheduled, ValidUntil: expires, Attributes: attributes}, nil
}
func (d Decision) ActiveAt(at time.Time) bool {
	instant := at.UTC()
	return !instant.Before(d.ValidFrom) && instant.Before(d.ValidUntil)
}
func (d Decision) Attribute(name string) string {
	return d.Attributes[strings.ToLower(strings.TrimSpace(name))]
}
func (d Decision) Clone() Decision {
	clone := d
	clone.Attributes = make(map[string]string, len(d.Attributes))
	for key, value := range d.Attributes {
		clone.Attributes[key] = value
	}
	return clone
}
