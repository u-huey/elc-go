package application

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type Guard struct {
	ChangeID          string
	Version           int
	ExpectedUpdatedAt time.Time
	ExpectedIDs       []string
	ExpectedDraft     string
	CreateKey         map[string]string
}

func (in SubmitInput) editsChange() bool {
	return in.Guard != nil && in.Guard.ChangeID != ""
}

func (s *Service) Editable(ctx context.Context, in SubmitInput) (c *domain.Change, err error) {
	err = s.store.InTx(ctx, func(repo domain.Repository, q db.Querier) error {
		c, err = s.editable(ctx, repo, q, in, false)
		return err
	})
	return c, err
}

func (s *Service) editable(ctx context.Context, repo domain.Repository, q db.Querier, in SubmitInput, lock bool) (*domain.Change, error) {
	c, err := s.find(ctx, repo, in.Guard.ChangeID, lock)
	if err != nil {
		return nil, err
	}
	if err := s.addContributors(ctx, q, c); err != nil {
		return nil, err
	}
	if err := c.CheckRequester(in.Actor, in.Via); err != nil {
		return nil, err
	}
	sameEntity := in.Action == domain.ActionCreate || c.EntityID == in.EntityID
	switch {
	case !c.HasAuthor(in.Actor):
		return nil, apperr.NewNotFoundError("yêu cầu")
	case !c.Open():
		return nil, domain.ErrNotPending
	case c.EntityType != in.EntityType || c.Action != in.Action || !sameEntity:
		return nil, apperr.NewValidationError("loại, hành động hoặc id không khớp với yêu cầu đang sửa", nil)
	case c.Version != in.Guard.Version:
		return nil, domain.ErrVersionMismatch
	}
	return c, nil
}

func checkQuota(ctx context.Context, repo domain.Repository, in SubmitInput) error {
	if in.Guard != nil && in.Guard.CreateKey != nil {
		id, err := repo.OpenCreateLike(ctx, in.Actor, in.EntityType, in.Guard.CreateKey, in.Guard.ChangeID)
		if err != nil {
			return err
		}
		if id != "" {
			return domain.OpenExists(id)
		}
	}
	usage, err := repo.MCPUsage(ctx, in.Actor)
	if err != nil {
		return err
	}
	return usage.Check(!in.editsChange())
}

func (s *Service) checkBase(ctx context.Context, q db.Querier, in SubmitInput, before json.RawMessage) error {
	m, err := s.module(in.EntityType)
	if err != nil {
		return err
	}
	current, err := m.Snapshot(ctx, q, in.EntityID)
	if err != nil {
		return err
	}
	var data json.RawMessage
	if current != nil {
		data = current.Data
	}
	if !sameJSON(data, before) {
		return domain.ErrStaleBase
	}
	if in.Action == domain.ActionCreate {
		return nil
	}
	return in.Guard.checkExpected(data)
}

func (g Guard) checkExpected(current json.RawMessage) error {
	changedAt, err := domain.LastChangedAt(current)
	if err != nil {
		return err
	}
	var base struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Drafts json.RawMessage `json:"drafts"`
	}
	if err := json.Unmarshal(current, &base); err != nil {
		return err
	}
	var same bool
	switch {
	case changedAt != nil && g.ExpectedUpdatedAt.IsZero():
		return apperr.NewValidationError("cần expected_updated_at", nil)
	case changedAt != nil:
		same = changedAt.Equal(g.ExpectedUpdatedAt)
	case base.Items != nil && len(g.ExpectedIDs) == 0:
		return apperr.NewValidationError("cần expected_ids", nil)
	case base.Items != nil:
		ids := make([]string, len(base.Items))
		for i, item := range base.Items {
			ids[i] = item.ID
		}
		same = slices.Equal(ids, g.ExpectedIDs)
	case base.Drafts != nil && g.ExpectedDraft == "":
		return apperr.NewValidationError("cần expected_draft", nil)
	case base.Drafts != nil:
		digest, err := domain.Digest(current)
		if err != nil {
			return err
		}
		same = digest == g.ExpectedDraft
	default:
		return apperr.NewValidationError("loại nội dung này chưa kiểm được bản gốc", nil)
	}
	if !same {
		return domain.ErrStaleBase
	}
	return nil
}
