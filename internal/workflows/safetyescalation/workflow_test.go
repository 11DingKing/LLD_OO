package safetyescalation

import (
	"context"
	"errors"
	"testing"
)

func TestSafetyEscalationAcknowledgesOnlySuccessfulDelivery(t *testing.T) {
	ctx := context.Background()
	sinkErr := errors.New("downstream offline")
	pipeline, err := New(SinkFunc(func(context.Context, string) error { return sinkErr }))
	if err != nil {
		t.Fatal(err)
	}
	defer pipeline.Close()
	if err := pipeline.Submit(ctx, "job"); !errors.Is(err, ErrDelivery) {
		t.Fatalf("submit error=%v", err)
	}
	status, _ := pipeline.Status(ctx, "job")
	receipts, _ := pipeline.ReceiptCount(ctx)
	if status != "failed" || receipts != 0 {
		t.Fatalf("status=%s receipts=%d", status, receipts)
	}
	ok, err := New(SinkFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer ok.Close()
	if err := ok.Submit(ctx, "next"); err != nil {
		t.Fatal(err)
	}
	status, _ = ok.Status(ctx, "next")
	receipts, _ = ok.ReceiptCount(ctx)
	if status != "delivered" || receipts != 1 {
		t.Fatalf("success status=%s receipts=%d", status, receipts)
	}
}
