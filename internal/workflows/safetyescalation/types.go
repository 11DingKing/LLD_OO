package safetyescalation

import "context"

type SinkFunc func(context.Context, string) error

func (f SinkFunc) Deliver(ctx context.Context, id string) error { return f(ctx, id) }
