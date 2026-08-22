package resource

import (
	"context"
	"fmt"
	"time"
)

// ValidateResourceController keeps transport lifecycle transitions explicit.
func ValidateResourceController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid resource state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("resource window expired")
	}
	return nil
}

func DescribeResourceController() map[string]string {
	return map[string]string{"domain": "resource", "category": "defer", "invariant": "resource release happens on every exit path"}
}
func NormalizeResourceController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableResourceController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
