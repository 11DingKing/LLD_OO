package telemetryforward

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrDelivery = errors.New("遥测转发 delivery failed")

type Sink interface {
	Deliver(context.Context, string) error
}
type Pipeline struct {
	mu       sync.Mutex
	status   map[string]string
	receipts []string
	sink     Sink
}

func New(s Sink) *Pipeline { return &Pipeline{status: make(map[string]string), sink: s} }
func (p *Pipeline) Submit(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("遥测转发 canceled: %w", err)
	}
	p.mu.Lock()
	p.status[id] = "sending"
	p.mu.Unlock()
	if err := p.sink.Deliver(ctx, id); err != nil {
		p.mu.Lock()
		p.status[id] = "failed"
		p.mu.Unlock()
		return fmt.Errorf("%w: %v", ErrDelivery, err)
	}
	p.mu.Lock()
	p.status[id] = "delivered"
	p.receipts = append(p.receipts, id)
	p.mu.Unlock()
	return nil
}
func (p *Pipeline) Status(id string) string { p.mu.Lock(); defer p.mu.Unlock(); return p.status[id] }
func (p *Pipeline) Receipts() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.receipts...)
}
