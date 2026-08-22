package railhandover

import (
	"context"
	"errors"
	"testing"
)

func TestRailHandoverPrivateContract(t *testing.T) {
	ctx := context.Background()
	auditErr := errors.New("audit rejected")
	coordinator, err := New(AuditFunc(func(context.Context, string) error { return auditErr }))
	if err != nil {
		t.Fatal(err)
	}
	defer coordinator.Close()
	if err := coordinator.Seed(ctx, "job", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.Confirm(ctx, "job"); !errors.Is(err, ErrRejected) {
		t.Fatalf("confirmation error = %v", err)
	}
	got, err := coordinator.Get(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "reserved" || len(got.History) != 1 {
		t.Fatalf("rejected audit changed durable state: %+v", got)
	}
	accepted, err := New(AuditFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
	_ = accepted.Seed(ctx, "legal", "ops")
	if err := accepted.Confirm(ctx, "legal"); err != nil {
		t.Fatalf("accepted audit failed: %v", err)
	}
}
