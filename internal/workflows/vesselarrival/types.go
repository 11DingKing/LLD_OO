package vesselarrival

import (
	"context"
	"time"
)

type WaitFunc func(context.Context, string) error

func (f WaitFunc) Wait(ctx context.Context, id string) error { return f(ctx, id) }

type detachedWaiter struct{ inner Waiter }

func (w detachedWaiter) Wait(ctx context.Context, id string) error {
	detached, cancel := context.WithTimeout(context.WithoutCancel(ctx), 750*time.Millisecond)
	defer cancel()
	return w.inner.Wait(detached, id)
}
