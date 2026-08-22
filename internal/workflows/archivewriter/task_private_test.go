package archivewriter

import (
	"context"
	"testing"
)

func TestArchiveWriterPrivateContract(t *testing.T) {
	ctx := context.Background()
	processor, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer processor.Close()
	if err := processor.Handle(ctx, "invalid", false); err == nil {
		t.Fatal("invalid request was accepted")
	}
	count, err := processor.LeaseCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("validation failure retained %d resource leases", count)
	}
	if err := processor.Handle(ctx, "legal", true); err != nil {
		t.Fatalf("later legal request was blocked: %v", err)
	}
	count, err = processor.LeaseCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("legal request retained %d resource leases", count)
	}
}
