package rollback

import (
	"context"
	"fmt"
	"time"
)

// ValidateRollbackController keeps transport lifecycle transitions explicit.
func ValidateRollbackController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid rollback state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("rollback window expired")
	}
	return nil
}

func DescribeRollbackController() map[string]string {
	return map[string]string{"domain": "rollback", "category": "error", "invariant": "audit rejection must roll back the reservation"}
}
func NormalizeRollbackController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableRollbackController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
