package dispatch

import (
	"context"
	"errors"
	"fmt"
	"github.com/11DingKing/LLD_OO/internal/model"
)

var ErrRole = errors.New("role not permitted")

func RequireRole(op model.Operator, allowed ...model.Role) error {
	for _, role := range allowed {
		if op.Role == role {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrRole, op.Role)
}
func ValidateRouteContext(ctx context.Context, op model.Operator, plan model.RoutePlan) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !op.Active {
		return ErrRole
	}
	if plan.Status == "closed" {
		return fmt.Errorf("closed route")
	}
	return nil
}
