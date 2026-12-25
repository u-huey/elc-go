package application

import (
	"context"
	"errors"
	"testing"

	"github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func errStatus(err error) int {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return 0
}

func TestSetApprover(t *testing.T) {
	ctx := context.Background()
	repo := newFakeUserRepository()
	root := seedActiveUser(t, repo, "root", "root@example.com", domain.RoleSuperAdmin)
	admin := seedActiveUser(t, repo, "admin1", "admin1@example.com", domain.RoleAdmin)
	member := seedActiveUser(t, repo, "member1", "member1@example.com", domain.RoleMember)

	if root.CanApprove() {
		t.Fatal("super_admin must not get approval on its own")
	}
	if _, err := SetApprover(ctx, repo, admin.ID(), admin.ID(), true); errStatus(err) != 403 {
		t.Fatalf("admin granting: want 403, got %v", err)
	}

	got, err := SetApprover(ctx, repo, root.ID(), admin.ID(), true)
	if err != nil || !got.CanApprove() {
		t.Fatalf("grant: %v", err)
	}
	got, err = SetApprover(ctx, repo, root.ID(), root.ID(), true)
	if err != nil || !got.CanApprove() {
		t.Fatalf("self grant: %v", err)
	}
	got, err = SetApprover(ctx, repo, root.ID(), admin.ID(), false)
	if err != nil || got.CanApprove() {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := SetApprover(ctx, repo, root.ID(), member.ID(), true); errStatus(err) != 400 {
		t.Fatalf("granting a member: want 400, got %v", err)
	}
	if _, err := SetApprover(ctx, repo, root.ID(), "missing", true); errStatus(err) != 404 {
		t.Fatalf("missing target: want 404, got %v", err)
	}

	root.SetRole(domain.RoleAdmin)
	if _, err := SetApprover(ctx, repo, root.ID(), admin.ID(), true); errStatus(err) != 403 {
		t.Fatalf("demoted actor still holding a super_admin token: want 403, got %v", err)
	}
}

func TestCanApprove_NeedsActiveStaff(t *testing.T) {
	repo := newFakeUserRepository()
	user := seedActiveUser(t, repo, "staff1", "staff1@example.com", domain.RoleUser)
	user.SetCanApprove(true)
	if !user.CanApprove() {
		t.Fatal("active staff with the flag must approve")
	}
	user.Disable()
	if user.CanApprove() {
		t.Error("disabled account must not approve")
	}
	user.Activate()
	user.SetRole(domain.RoleMember)
	if user.CanApprove() {
		t.Error("member must not approve")
	}
}
