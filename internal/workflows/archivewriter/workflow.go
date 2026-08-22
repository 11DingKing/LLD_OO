package archivewriter

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrUnavailable = errors.New("归档写入器 unavailable")

type Pool struct {
	token  chan struct{}
	mu     sync.Mutex
	leases int
}

func NewPool() *Pool { p := &Pool{token: make(chan struct{}, 1)}; p.token <- struct{}{}; return p }
func (p *Pool) Acquire(ctx context.Context) (func(), error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.token:
		p.mu.Lock()
		p.leases++
		p.mu.Unlock()
		var once sync.Once
		return func() { once.Do(func() { p.mu.Lock(); p.leases--; p.mu.Unlock(); p.token <- struct{}{} }) }, nil
	}
}
func (p *Pool) Leases() int { p.mu.Lock(); defer p.mu.Unlock(); return p.leases }

type Processor struct{ pool *Pool }

func New(p *Pool) *Processor { return &Processor{pool: p} }
func (p *Processor) Handle(ctx context.Context, id string, valid bool) error {
	release, err := p.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer release()
	if !valid {
		return fmt.Errorf("%w: invalid request", ErrUnavailable)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_ = id
	return nil
}
