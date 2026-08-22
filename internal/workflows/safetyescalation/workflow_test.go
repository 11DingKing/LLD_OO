package safetyescalation

import (
	"context"
	"testing"
)

func TestSafetyEscalationRecordsAcceptedDelivery(t *testing.T) {
	ctx := context.Background()
	pipeline, err := New(SinkFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Close()
	if err := pipeline.Submit(ctx, "job"); err != nil {
		t.Fatal(err)
	}
	status, err := pipeline.Status(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	receipts, err := pipeline.ReceiptCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if status != "delivered" || receipts != 1 {
		t.Fatalf("status=%s receipts=%d", status, receipts)
	}
}
