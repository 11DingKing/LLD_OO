package vesselarrival

import "context"

type WaitFunc func(context.Context, string) error

func (f WaitFunc) Wait(ctx context.Context, id string) error { return f(ctx, id) }
