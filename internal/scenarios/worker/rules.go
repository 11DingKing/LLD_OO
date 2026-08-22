package worker

import (
	"context"
	"fmt"
	"time"
)

// ValidateWorkerController keeps transport lifecycle transitions explicit.
func ValidateWorkerController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid worker state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("worker window expired")
	}
	return nil
}

func DescribeWorkerController() map[string]string {
	return map[string]string{"domain": "worker", "category": "concurrency", "invariant": "worker stop must be idempotent"}
}
func NormalizeWorkerController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableWorkerController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
