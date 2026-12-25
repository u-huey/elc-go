package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func SetApprover(ctx context.Context, userRepo domain.UserRepository, actorID, targetID string, canApprove bool) (*domain.User, error) {
	actor, err := userRepo.GetByID(ctx, actorID)
	if err != nil {
		return nil, apperr.NewInternalError(err)
	}
	if actor == nil || !actor.IsActive() || actor.Role() != domain.RoleSuperAdmin {
		return nil, apperr.NewForbiddenError("chỉ super_admin được cấp hoặc gỡ quyền duyệt")
	}
	target, err := userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, apperr.NewInternalError(err)
	}
	if target == nil {
		return nil, apperr.NewNotFoundError("user")
	}
	if canApprove && (!target.IsActive() || !target.Role().HasPermission(domain.PermissionContentWrite)) {
		return nil, apperr.NewValidationError("chỉ cấp quyền duyệt cho tài khoản nhân sự đang hoạt động", nil)
	}
	updated, err := userRepo.SetCanApprove(ctx, targetID, canApprove)
	if err != nil {
		return nil, apperr.NewInternalError(err)
	}
	return updated, nil
}
