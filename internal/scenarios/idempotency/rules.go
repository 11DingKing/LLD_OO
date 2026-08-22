package idempotency

import (
	"context"
	"fmt"
	"time"
)

// ValidateIdempotencyController keeps transport lifecycle transitions explicit.
func ValidateIdempotencyController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid idempotency state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("idempotency window expired")
	}
	return nil
}

func DescribeIdempotencyController() map[string]string {
	return map[string]string{"domain": "idempotency", "category": "other", "invariant": "retries with one key produce one operation"}
}
func NormalizeIdempotencyController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableIdempotencyController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                      { return err.Error() != "" }
