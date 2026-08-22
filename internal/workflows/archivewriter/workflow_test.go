package archivewriter

import (
	"context"
	"testing"
)

func TestArchiveWriterProcessesValidRequest(t *testing.T) {
	ctx := context.Background()
	processor, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer processor.Close()
	if err := processor.Handle(ctx, "job", true); err != nil {
		t.Fatal(err)
	}
	count, err := processor.LeaseCount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("completed request retained %d leases", count)
	}
}
