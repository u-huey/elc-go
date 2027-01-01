package application

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/u-huey/elc-go/internal/category/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const CategoryEntity = "category"

type CategoryStore interface {
	domain.CategoryRepository
	Lock(ctx context.Context, id string) (*domain.Category, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
	ProjectTypeIDs(ctx context.Context, id string) ([]string, error)
}

type CategoryChanges struct {
	Repo func(db.Querier) CategoryStore
}

type categorySnapshot struct {
	CategoryView
	ProjectTypeIDs []string `json:"project_type_ids"`
}

var (
	categoryCreateFields = changes.JSONFields(reflect.TypeOf(CreateCategoryRequest{}))
	categoryUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateCategoryRequest{}))
)

var categoryClearable = []string{"group_id", "image_url", "meta_title", "meta_description"}

func (c CategoryChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	repo := c.Repo(q)
	category, err := repo.Lock(ctx, id)
	if err != nil || category == nil {
		return nil, err
	}
	projectTypes, err := repo.ProjectTypeIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	return changes.Encode(category.Name(), categorySnapshot{newBareCategoryView(category), projectTypes})
}

func (c CategoryChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, categoryCreateFields, categoryUpdateFields, categoryClearable...)
	if err != nil || action != changes.ActionCreate {
		return out, err
	}
	return changes.Complete(out, categoryCreateFields)
}

func (c CategoryChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	merged, err := changes.MergePayload(c, action, base, patch)
	if err != nil || action != changes.ActionUpdate {
		return merged, err
	}
	return changes.DropNulls(merged, "content")
}

func (c CategoryChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req CreateCategoryRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c CategoryChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateCategoryRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if string(req.Content) == "null" {
			req.Content = nil
		}
		input := toCreateCategoryInput(req)
		input.ID = id
		_, err := CreateCategory(ctx, repo, input)
		return err
	}

	category, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if category == nil || category.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("category")
	}
	switch action {
	case changes.ActionUpdate:
		payload, err := changes.BlankNulls(payload, categoryClearable...)
		if err != nil {
			return err
		}
		var req UpdateCategoryRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err = UpdateCategory(ctx, repo, toUpdateCategoryInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteCategory(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreCategory(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
