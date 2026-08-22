package snapshot

import "testing"

func TestSnapshotControllerIsolationContract(t *testing.T) {
	c := New()
	values := c.Values()
	values[0] = "changed"
	again := c.Values()
	if again[0] != "rail" {
		t.Fatalf("returned slice polluted state: %v", again)
	}
}
