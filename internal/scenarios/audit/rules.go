package audit

import (
	"context"
	"fmt"
	"time"
)

// ValidateAuditController keeps transport lifecycle transitions explicit.
func ValidateAuditController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid audit state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("audit window expired")
	}
	return nil
}

func DescribeAuditController() map[string]string {
	return map[string]string{"domain": "audit", "category": "error", "invariant": "audit storage failures must be visible"}
}
func NormalizeAuditController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableAuditController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                { return err.Error() != "" }
