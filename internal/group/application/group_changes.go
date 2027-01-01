package application

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/group/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const GroupEntity = "category_group"

type GroupStore interface {
	domain.GroupRepository
	Lock(ctx context.Context, id string) (*domain.Group, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
	ChildCategories(ctx context.Context, id string) ([]domain.ChildCategory, error)
}

type GroupChanges struct {
	Repo func(db.Querier) GroupStore
}

type groupSnapshot struct {
	GroupView
	Categories []domain.ChildCategory `json:"categories"`
}

var (
	groupCreateFields = changes.JSONFields(reflect.TypeOf(CreateGroupRequest{}))
	groupUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateGroupRequest{}))
)

var groupClearable = []string{"image_url", "meta_title", "meta_description"}

func (c GroupChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	repo := c.Repo(q)
	group, err := repo.Lock(ctx, id)
	if err != nil || group == nil {
		return nil, err
	}
	children, err := repo.ChildCategories(ctx, id)
	if err != nil {
		return nil, err
	}
	return changes.Encode(group.Name(), groupSnapshot{NewGroupView(group), children})
}

func (c GroupChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, groupCreateFields, groupUpdateFields, groupClearable...)
	if err != nil || action != changes.ActionCreate {
		return out, err
	}
	return changes.Complete(out, groupCreateFields)
}

func (c GroupChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	merged, err := changes.MergePayload(c, action, base, patch)
	if err != nil || action != changes.ActionUpdate {
		return merged, err
	}
	return changes.DropNulls(merged, "content")
}

func (c GroupChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req CreateGroupRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c GroupChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateGroupRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if string(req.Content) == "null" {
			req.Content = nil
		}
		input := toCreateGroupInput(req)
		input.ID = id
		_, err := CreateGroup(ctx, repo, input)
		return err
	}

	group, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if group == nil || group.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("group")
	}
	switch action {
	case changes.ActionUpdate:
		payload, err := changes.BlankNulls(payload, groupClearable...)
		if err != nil {
			return err
		}
		var req UpdateGroupRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err = UpdateGroup(ctx, repo, toUpdateGroupInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteGroup(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreGroup(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
