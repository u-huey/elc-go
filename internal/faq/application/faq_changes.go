package application

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/faq/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const FAQEntity = "faq"

type FAQStore interface {
	domain.FAQRepository
	Lock(ctx context.Context, id string) (*domain.FAQ, error)
	LockOwner(ctx context.Context, ownerID string) ([]*domain.FAQ, error)
}

type FAQChanges struct {
	Repo func(db.Querier) FAQStore
}

var (
	faqCreateFields = changes.JSONFields(reflect.TypeOf(CreateFAQRequest{}))
	faqUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateFAQRequest{}))
)

func (c FAQChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	faq, err := c.Repo(q).Lock(ctx, id)
	if err != nil || faq == nil {
		return nil, err
	}
	return changes.Encode(faq.Question(), NewFAQView(faq))
}

func (c FAQChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, faqCreateFields, faqUpdateFields)
}

func (c FAQChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c FAQChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateFAQRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateFAQInput(req)
		input.ID = id
		_, err := CreateFAQ(ctx, repo, input)
		return err
	}

	faq, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if faq == nil {
		return apperr.NewNotFoundError("faq")
	}
	switch action {
	case changes.ActionUpdate:
		var req UpdateFAQRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err := UpdateFAQ(ctx, repo, toUpdateFAQInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteFAQ(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
