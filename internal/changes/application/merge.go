package application

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func (s *Service) Merge(entityType string, action domain.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	m, err := s.merger(entityType)
	if err != nil {
		return nil, err
	}
	return m.Merge(action, base, patch)
}

func (s *Service) MergeCurrent(ctx context.Context, entityType, entityID string, patch json.RawMessage) (json.RawMessage, error) {
	m, err := s.merger(entityType)
	if err != nil {
		return nil, err
	}
	if uuid.Validate(entityID) != nil {
		return nil, apperr.NewValidationError("id sai định dạng", nil)
	}
	var current *domain.Snapshot
	err = s.store.InTx(ctx, func(_ domain.Repository, q db.Querier) error {
		current, err = m.Snapshot(ctx, q, entityID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, apperr.NewNotFoundError("nội dung")
	}
	return m.Merge(domain.ActionUpdate, current.Data, patch)
}

func (s *Service) merger(entityType string) (domain.Merger, error) {
	m, err := s.module(entityType)
	if err != nil {
		return nil, err
	}
	merger, ok := m.(domain.Merger)
	if !ok {
		return nil, apperr.NewValidationError("loại nội dung chưa gộp được từng phần: "+entityType, nil)
	}
	return merger, nil
}
