package railhandover

import (
	"context"
	"errors"
	"testing"
)

func TestRailHandoverAuditControlsDurableTransition(t *testing.T) {
	ctx := context.Background()
	auditErr := errors.New("audit unavailable")
	c, err := New(AuditFunc(func(context.Context, string) error { return auditErr }))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Seed(ctx, "job", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := c.Confirm(ctx, "job"); !errors.Is(err, ErrRejected) {
		t.Fatalf("confirm error=%v", err)
	}
	got, err := c.Get(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "reserved" || len(got.History) != 1 {
		t.Fatalf("rejected audit changed state: %+v", got)
	}
	ok, err := New(AuditFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer ok.Close()
	if err := ok.Seed(ctx, "next", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := ok.Confirm(ctx, "next"); err != nil {
		t.Fatal(err)
	}
	confirmed, _ := ok.Get(ctx, "next")
	if confirmed.Status != "confirmed" {
		t.Fatalf("confirmed state=%s", confirmed.Status)
	}
}
