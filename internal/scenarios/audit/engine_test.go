package audit

import (
	"context"
	"testing"
	"time"
)

func TestHealthyAuditController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Record(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateAuditController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestAuditControllerRepeat(t *testing.T) {
	if _, err := New().Record(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
