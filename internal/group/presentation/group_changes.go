package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/group/application"
	"github.com/u-huey/elc-go/internal/group/domain"
	"github.com/u-huey/elc-go/internal/group/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const GroupEntity = "category_group"

type GroupStore interface {
	domain.GroupRepository
	Lock(ctx context.Context, id string) (*domain.Group, error)
	ChildCategories(ctx context.Context, id string) ([]domain.ChildCategory, error)
}

func NewGroupStore(q db.Querier) GroupStore { return infrastructure.NewPostgresGroupRepository(q) }

type GroupChanges struct {
	Repo func(db.Querier) GroupStore
}

type groupSnapshot struct {
	groupResponse
	Categories []domain.ChildCategory `json:"categories"`
}

var (
	groupCreateFields = changes.JSONFields(reflect.TypeOf(createGroupRequest{}))
	groupUpdateFields = changes.JSONFields(reflect.TypeOf(updateGroupRequest{}))
)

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
	return changes.Encode(group.Name(), groupSnapshot{toGroupResponse(group), children})
}

func (c GroupChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, groupCreateFields, groupUpdateFields)
}

func (c GroupChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createGroupRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateGroupInput(req)
		input.ID = id
		_, err := application.CreateGroup(ctx, repo, input)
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
		var req updateGroupRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err := application.UpdateGroup(ctx, repo, toUpdateGroupInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteGroup(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestoreGroup(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
