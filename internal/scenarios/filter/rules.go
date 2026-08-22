package filter

import (
	"context"
	"fmt"
	"time"
)

// ValidateFilterController keeps transport lifecycle transitions explicit.
func ValidateFilterController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid filter state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("filter window expired")
	}
	return nil
}

func DescribeFilterController() map[string]string {
	return map[string]string{"domain": "filter", "category": "slice", "invariant": "filters do not mutate the caller input"}
}
func NormalizeFilterController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableFilterController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
