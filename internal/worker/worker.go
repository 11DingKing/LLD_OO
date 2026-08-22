package worker

import (
	"context"
	"errors"
	"github.com/11DingKing/LLD_OO/internal/db"
	"log/slog"
	"sync"
	"time"
)

type Worker struct {
	store *db.Store
	stop  chan struct{}
	done  chan struct{}
	once  sync.Once
}

func New(store *db.Store) *Worker {
	return &Worker{store: store, stop: make(chan struct{}), done: make(chan struct{})}
}
func (w *Worker) Run(ctx context.Context) {
	defer close(w.done)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stop:
			return
		case <-ticker.C:
			if err := w.reconcile(ctx); err != nil {
				slog.Error("reconcile", "error", err)
			}
		}
	}
}
func (w *Worker) reconcile(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := w.store.DB.ExecContext(ctx, `DELETE FROM sessions WHERE revoked=1 OR expires_at < datetime('now')`)
	return err
}
func (w *Worker) Stop() {
	w.once.Do(func() { close(w.stop) })
	select {
	case <-w.done:
	case <-time.After(2 * time.Second):
	}
}

var ErrWorkerStopped = errors.New("worker stopped")
