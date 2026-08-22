package archivewriter

import (
	"context"
	"testing"
)

func TestArchiveWriterReleasesLeaseOnEveryExit(t *testing.T) {
	ctx := context.Background()
	processor, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer processor.Close()
	if err := processor.Handle(ctx, "bad", false); err == nil {
		t.Fatal("invalid request accepted")
	}
	count, err := processor.LeaseCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("lease count=%d", count)
	}
	if err := processor.Handle(ctx, "good", true); err != nil {
		t.Fatalf("valid request blocked: %v", err)
	}
	count, _ = processor.LeaseCount(ctx)
	if count != 0 {
		t.Fatalf("valid request leaked lease: %d", count)
	}
}
