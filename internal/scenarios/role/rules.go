package role

import (
	"context"
	"fmt"
	"time"
)

// ValidateRoleController keeps transport lifecycle transitions explicit.
func ValidateRoleController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid role state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("role window expired")
	}
	return nil
}

func DescribeRoleController() map[string]string {
	return map[string]string{"domain": "role", "category": "nil", "invariant": "inactive operators cannot authorize actions"}
}
func NormalizeRoleController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableRoleController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool               { return err.Error() != "" }
