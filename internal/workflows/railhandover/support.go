package railhandover

import "context"

type AuditFunc func(context.Context, string) error

func (f AuditFunc) Record(ctx context.Context, id string) error { return f(ctx, id) }
