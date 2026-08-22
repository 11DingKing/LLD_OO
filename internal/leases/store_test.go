package leases

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLeaseGenerationRejectsOldOwner(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/leases.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	first, err := store.Acquire(ctx, "scanner-1", "alice", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Acquire(ctx, "scanner-1", "bob", time.Minute); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy=%v", err)
	}
	now = now.Add(2 * time.Minute)
	second, err := store.Acquire(ctx, "scanner-1", "bob", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if second.Generation <= first.Generation || second.Token == first.Token {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	if err = store.Release(ctx, first); !errors.Is(err, ErrStaleToken) {
		t.Fatalf("old release=%v", err)
	}
	current, err := store.Get(ctx, "scanner-1")
	if err != nil || current.Owner != "bob" {
		t.Fatalf("current=%+v err=%v", current, err)
	}
}
func TestLeaseRenewAndRelease(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, _ := Open(t.TempDir()+"/renew.db", func() time.Time { return now })
	defer store.Close()
	lease, _ := store.Acquire(context.Background(), "crane-1", "ops", time.Minute)
	renewed, err := store.Renew(context.Background(), lease, 2*time.Minute)
	if err != nil || !renewed.ExpiresAt.Equal(now.Add(2*time.Minute)) {
		t.Fatalf("renewed=%+v err=%v", renewed, err)
	}
	if err = store.Release(context.Background(), renewed); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Get(context.Background(), "crane-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get=%v", err)
	}
}
