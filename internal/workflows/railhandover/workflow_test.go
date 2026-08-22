package railhandover

import (
	"context"
	"testing"
)

func TestRailHandoverConfirmsAcceptedAudit(t *testing.T) {
	ctx := context.Background()
	coordinator, err := New(AuditFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer coordinator.Close()
	if err := coordinator.Seed(ctx, "job", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.Confirm(ctx, "job"); err != nil {
		t.Fatal(err)
	}
	confirmed, err := coordinator.Get(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	if confirmed.Status != "confirmed" || len(confirmed.History) != 2 {
		t.Fatalf("confirmed item=%+v", confirmed)
	}
}
