package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/hp-page/application"
	"github.com/u-huey/elc-go/internal/hp-page/domain"
	"github.com/u-huey/elc-go/internal/hp-page/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const HpPageEntity = "hp_page"

type HpPageStore interface {
	domain.HpPageRepository
	Lock(ctx context.Context, id string) (*domain.HpPage, error)
}

func NewHpPageStore(q db.Querier) HpPageStore { return infrastructure.NewPostgresHpPageRepository(q) }

type HpPageChanges struct {
	Repo func(db.Querier) HpPageStore
}

var hpPageFields = changes.JSONFields(reflect.TypeOf(createHpPageRequest{}))

func (c HpPageChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	page, err := c.Repo(q).Lock(ctx, id)
	if err != nil || page == nil {
		return nil, err
	}
	return changes.Encode(page.Name(), toHpPageResponse(page))
}

func (c HpPageChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	var out json.RawMessage
	var err error
	switch action {
	case changes.ActionCreate:
		out, err = changes.CanonicalRequest(action, payload, hpPageFields, hpPageFields)
	case changes.ActionUpdate:
		out, err = changes.Canonical(payload, hpPageFields)
	}
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "content")
}

func (c HpPageChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createHpPageRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateHpPageInput(req)
		input.ID = id
		_, err := application.CreateHpPage(ctx, repo, input)
		return err
	}

	page, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if page == nil || page.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("hp_page")
	}
	switch action {
	case changes.ActionUpdate:
		var req updateHpPageRequest
		if err := changes.Overlay(toHpPageResponse(page), payload, &req); err != nil {
			return err
		}
		_, err := application.UpdateHpPage(ctx, repo, toUpdateHpPageInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteHpPage(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestoreHpPage(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
