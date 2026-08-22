package safetyescalation

import (
	"context"

	"github.com/11DingKing/LLD_OO/internal/storage/workflowdb"
)

type sqliteRepository struct{ store *workflowdb.Store }

func openRepository() (*sqliteRepository, error) {
	store, err := workflowdb.Open(":memory:")
	if err != nil {
		return nil, err
	}
	return &sqliteRepository{store: store}, nil
}
func (r *sqliteRepository) Close() error { return r.store.Close() }

func (r *sqliteRepository) RecordFailure(ctx context.Context, id string, cause error) error {
	return r.store.RecordFailure(ctx, "safetyescalation", id, cause)
}
func (r *sqliteRepository) RecordSuccess(ctx context.Context, id string) error {
	return r.store.RecordSuccess(ctx, "safetyescalation", id)
}
func (r *sqliteRepository) Status(ctx context.Context, id string) (string, error) {
	return r.store.Status(ctx, "safetyescalation", id)
}
func (r *sqliteRepository) ReceiptCount(ctx context.Context) (int, error) {
	return r.store.ReceiptCount(ctx, "safetyescalation")
}

func (r *sqliteRepository) PrepareSuccess(ctx context.Context, id string) error {
	return r.store.RecordSuccess(ctx, "safetyescalation", id)
}
