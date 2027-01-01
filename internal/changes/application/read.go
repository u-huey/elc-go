package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Detail struct {
	Change *domain.Change
	Events []domain.Event
}

func (s *Service) IsApprover(ctx context.Context, actor string) (bool, error) {
	return s.approvers.CanApprove(ctx, actor)
}

func (s *Service) MCPUsage(ctx context.Context, userID string) (domain.MCPUsage, error) {
	return s.store.Read().MCPUsage(ctx, userID)
}

func (s *Service) Open(ctx context.Context, entityType, entityID string) (*domain.Change, error) {
	return s.store.Read().LockOpen(ctx, entityType, entityID)
}

func (s *Service) Get(ctx context.Context, id, actor string) (*Detail, error) {
	repo := s.store.Read()
	c, err := s.find(ctx, repo, id, false)
	if err != nil {
		return nil, err
	}
	if !c.HasAuthor(actor) {
		if err := s.requireApprover(ctx, actor); err != nil {
			return nil, apperr.NewForbiddenError("chỉ người soạn và người duyệt xem được yêu cầu này")
		}
	}
	events, err := repo.Events(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Detail{Change: c, Events: events}, nil
}

func (s *Service) List(ctx context.Context, actor string, f domain.Filter) ([]*domain.Change, int, error) {
	own := f.Author == actor
	oneEntity := f.EntityType != "" && f.EntityID != ""
	if !own && !oneEntity {
		if err := s.requireApprover(ctx, actor); err != nil {
			return nil, 0, apperr.NewForbiddenError("chỉ người duyệt xem được toàn bộ danh sách, dùng mine=true")
		}
	}
	return s.store.Read().List(ctx, f)
}
