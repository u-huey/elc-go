package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type staffChecker interface {
	IsStaff(ctx context.Context, userID string) (bool, error)
}

func requireStaff(ctx context.Context, users staffChecker, userID string) error {
	staff, err := users.IsStaff(ctx, userID)
	if err != nil {
		return err
	}
	if !staff {
		return apperr.NewForbiddenError("insufficient permission")
	}
	return nil
}
