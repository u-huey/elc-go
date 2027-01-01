package application

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/u-huey/elc-go/internal/brand/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const BrandEntity = "brand"

type BrandStore interface {
	domain.BrandRepository
	Lock(ctx context.Context, id string) (*domain.Brand, error)
}

type BrandChanges struct {
	Repo func(db.Querier) BrandStore
}

var (
	brandCreateFields = changes.JSONFields(reflect.TypeOf(CreateBrandRequest{}))
	brandUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateBrandRequest{}))
)

func (c BrandChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	brand, err := c.Repo(q).Lock(ctx, id)
	if err != nil || brand == nil {
		return nil, err
	}
	return changes.Encode(brand.Name(), NewBrandView(brand))
}

func (c BrandChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, brandCreateFields, brandUpdateFields)
}

func (c BrandChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	merged, err := changes.MergePayload(c, action, base, patch)
	if err != nil || action != changes.ActionUpdate {
		return merged, err
	}
	return changes.DropNulls(merged, "content")
}

func (c BrandChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateBrandRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateBrandInput(req)
		input.ID = id
		_, err := CreateBrand(ctx, repo, input)
		return err
	}

	brand, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if brand == nil || brand.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("brand")
	}
	switch action {
	case changes.ActionUpdate:
		var req UpdateBrandRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err := UpdateBrand(ctx, repo, toUpdateBrandInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteBrand(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreBrand(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
