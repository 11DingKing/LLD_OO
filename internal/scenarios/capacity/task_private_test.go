package capacity

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestCapacityControllerConcurrentContract(t *testing.T) {
	c := New()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, _ = c.Reserve(context.Background(), fmt.Sprintf("k-%d", i), 1)
		}(i)
	}
	close(start)
	wg.Wait()
	if c.value != 64 {
		t.Fatalf("lost concurrent updates: %d", c.value)
	}
}
