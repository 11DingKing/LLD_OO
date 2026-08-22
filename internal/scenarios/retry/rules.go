package retry

import (
	"context"
	"fmt"
	"time"
)

// ValidateRetryController keeps transport lifecycle transitions explicit.
func ValidateRetryController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid retry state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("retry window expired")
	}
	return nil
}

func DescribeRetryController() map[string]string {
	return map[string]string{"domain": "retry", "category": "context", "invariant": "cancelled work must stop retrying"}
}
func NormalizeRetryController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableRetryController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                { return err.Error() != "" }
