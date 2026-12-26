package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/page/application"
	"github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/page/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const PageEntity = "page"

type PageStore interface {
	domain.PageRepository
	Lock(ctx context.Context, id string) (*domain.Page, error)
}

func NewPageStore(q db.Querier) PageStore { return infrastructure.NewPostgresPageRepository(q) }

type PageChanges struct {
	Repo func(db.Querier) PageStore
}

var pageFields = changes.JSONFields(reflect.TypeOf(domain.CreatePageInput{}))

func (c PageChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	page, err := c.Repo(q).Lock(ctx, id)
	if err != nil || page == nil {
		return nil, err
	}
	return changes.Encode(page.Title(), toPageDTO(page))
}

func (c PageChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	var out json.RawMessage
	var err error
	switch action {
	case changes.ActionCreate:
		out, err = changes.CanonicalRequest(action, payload, pageFields, pageFields)
	case changes.ActionUpdate:
		out, err = changes.Canonical(payload, pageFields)
	}
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "content")
}

func (c PageChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var input domain.CreatePageInput
		if err := changes.Decode(payload, &input); err != nil {
			return err
		}
		input.ID = id
		_, err := application.CreatePage(ctx, repo, input)
		return err
	}

	page, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if page == nil || (page.DeletedAt() != nil) != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("page")
	}
	switch action {
	case changes.ActionUpdate:
		var input domain.UpdatePageInput
		if err := changes.Overlay(toPageDTO(page), payload, &input); err != nil {
			return err
		}
		input.ID = id
		_, err := application.UpdatePage(ctx, repo, input)
		return err
	case changes.ActionDelete:
		return application.DeletePage(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestorePage(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
