package safetyescalation

import (
	"context"
	"errors"
	"testing"
)

func TestSafetyEscalationPrivateContract(t *testing.T) {
	ctx := context.Background()
	sinkErr := errors.New("downstream rejected")
	pipeline, err := New(SinkFunc(func(context.Context, string) error { return sinkErr }))
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Close()
	if err := pipeline.Submit(ctx, "job"); !errors.Is(err, ErrDelivery) {
		t.Fatalf("delivery error = %v", err)
	}
	status, err := pipeline.Status(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	receipts, err := pipeline.ReceiptCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if status != "failed" || receipts != 0 {
		t.Fatalf("failed delivery status=%s receipts=%d", status, receipts)
	}
	accepted, err := New(SinkFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
	if err := accepted.Submit(ctx, "legal"); err != nil {
		t.Fatalf("accepted delivery failed: %v", err)
	}
}
