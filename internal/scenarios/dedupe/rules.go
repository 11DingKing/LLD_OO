package dedupe

import (
	"context"
	"fmt"
	"time"
)

// ValidateDedupeController keeps transport lifecycle transitions explicit.
func ValidateDedupeController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid dedupe state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("dedupe window expired")
	}
	return nil
}

func DescribeDedupeController() map[string]string {
	return map[string]string{"domain": "dedupe", "category": "concurrency", "invariant": "concurrent duplicate markers produce one winner"}
}
func NormalizeDedupeController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableDedupeController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
