package quota

import (
	"context"
	"testing"
	"time"
)

func TestHealthyQuotaController(t *testing.T) {
	c := New()
	ctx := context.Background()
	got, err := c.Consume(ctx, "seed", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty result")
	}
	if err := ValidateQuotaController(ctx, c.State(), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(c.Values()) != 5 {
		t.Fatalf("values=%d", len(c.Values()))
	}
}
func TestQuotaControllerRepeat(t *testing.T) {
	if _, err := New().Consume(context.Background(), "repeat", 1); err != nil {
		t.Fatal(err)
	}
}
