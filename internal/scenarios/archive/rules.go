package archive

import (
	"context"
	"fmt"
	"time"
)

// ValidateArchiveController keeps transport lifecycle transitions explicit.
func ValidateArchiveController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid archive state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("archive window expired")
	}
	return nil
}

func DescribeArchiveController() map[string]string {
	return map[string]string{"domain": "archive", "category": "defer", "invariant": "archive writers report close errors"}
}
func NormalizeArchiveController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableArchiveController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
