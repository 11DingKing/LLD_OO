package publish

import (
	"context"
	"fmt"
	"time"
)

// ValidatePublishController keeps transport lifecycle transitions explicit.
func ValidatePublishController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid publish state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("publish window expired")
	}
	return nil
}

func DescribePublishController() map[string]string {
	return map[string]string{"domain": "publish", "category": "other", "invariant": "a plan may only advance through legal states"}
}
func NormalizePublishController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryablePublishController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
