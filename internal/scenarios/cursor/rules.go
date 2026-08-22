package cursor

import (
	"context"
	"fmt"
	"time"
)

// ValidateCursorController keeps transport lifecycle transitions explicit.
func ValidateCursorController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid cursor state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("cursor window expired")
	}
	return nil
}

func DescribeCursorController() map[string]string {
	return map[string]string{"domain": "cursor", "category": "slice", "invariant": "page cursors must be stable across calls"}
}
func NormalizeCursorController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableCursorController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
