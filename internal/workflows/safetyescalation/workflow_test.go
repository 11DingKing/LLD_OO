package safetyescalation

import (
	"context"
	"testing"
	"time"
)

func TestSafetyEscalationHealthyWorkflow(t *testing.T) {
	s := SinkFunc(func(context.Context, string) error { return nil })
	p := New(s)
	if err := p.Submit(context.Background(), "job"); err != nil {
		t.Fatal(err)
	}
	if p.Status("job") != "delivered" || len(p.Receipts()) != 1 {
		t.Fatal("delivery not finalized")
	}
	_ = time.Second
}
