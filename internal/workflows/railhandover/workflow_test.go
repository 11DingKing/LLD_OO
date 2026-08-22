package railhandover

import (
	"context"
	"testing"
	"time"
)

func TestRailHandoverHealthyWorkflow(t *testing.T) {
	a := AuditFunc(func(context.Context, string) error { return nil })
	c := New(a)
	c.Seed("job", "ops")
	if err := c.Confirm(context.Background(), "job"); err != nil {
		t.Fatal(err)
	}
	if got := c.Get("job"); got.Status != "confirmed" {
		t.Fatalf("state=%+v", got)
	}
	_ = time.Second
}
