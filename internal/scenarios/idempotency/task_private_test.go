package idempotency

import (
	"context"
	"testing"
)

func TestIdempotencyControllerLifecycleContract(t *testing.T) {
	c := New()
	first, err := c.Accept(context.Background(), "shipment-7", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.Accept(context.Background(), "shipment-7", 1)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || c.value != 1 {
		t.Fatalf("duplicate changed state: first=%q second=%q value=%d", first, second, c.value)
	}
}
