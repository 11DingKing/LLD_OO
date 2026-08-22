package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/11DingKing/LLD_OO/internal/config"
	"github.com/11DingKing/LLD_OO/internal/db"
	"github.com/11DingKing/LLD_OO/internal/httpapi"
	"github.com/11DingKing/LLD_OO/internal/worker"
)

func main() {
	cfg := config.Load()
	store, err := db.Open(cfg.DatabasePath)
	if err != nil {
		slog.Error("database", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	jobs := worker.New(store)
	go jobs.Run(ctx)
	srv := &http.Server{Addr: cfg.HTTPAddress, Handler: httpapi.New(store, cfg)}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http", "error", err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	jobs.Stop()
}
