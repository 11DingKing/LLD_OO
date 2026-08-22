package version

import (
	"context"
	"fmt"
	"time"
)

// ValidateVersionController keeps transport lifecycle transitions explicit.
func ValidateVersionController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid version state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("version window expired")
	}
	return nil
}

func DescribeVersionController() map[string]string {
	return map[string]string{"domain": "version", "category": "concurrency", "invariant": "stale versions cannot overwrite newer dispatch plans"}
}
func NormalizeVersionController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableVersionController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
