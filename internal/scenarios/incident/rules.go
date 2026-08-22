package incident

import (
	"context"
	"fmt"
	"time"
)

// ValidateIncidentController keeps transport lifecycle transitions explicit.
func ValidateIncidentController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid incident state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("incident window expired")
	}
	return nil
}

func DescribeIncidentController() map[string]string {
	return map[string]string{"domain": "incident", "category": "error", "invariant": "failed escalation must preserve the open incident"}
}
func NormalizeIncidentController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableIncidentController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
