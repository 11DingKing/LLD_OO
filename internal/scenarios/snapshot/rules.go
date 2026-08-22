package snapshot

import (
	"context"
	"fmt"
	"time"
)

// ValidateSnapshotController keeps transport lifecycle transitions explicit.
func ValidateSnapshotController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid snapshot state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("snapshot window expired")
	}
	return nil
}

func DescribeSnapshotController() map[string]string {
	return map[string]string{"domain": "snapshot", "category": "slice", "invariant": "returned snapshots must not share mutable storage"}
}
func NormalizeSnapshotController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableSnapshotController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
