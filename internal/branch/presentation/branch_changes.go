package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/u-huey/elc-go/internal/branch/application"
	"github.com/u-huey/elc-go/internal/branch/domain"
	"github.com/u-huey/elc-go/internal/branch/infrastructure"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const BranchEntity = "branch"

type BranchStore interface {
	domain.BranchRepository
	Lock(ctx context.Context, id string) (*domain.Branch, error)
}

func NewBranchStore(q db.Querier) BranchStore { return infrastructure.NewPostgresBranchRepository(q) }

type BranchChanges struct {
	Repo func(db.Querier) BranchStore
}

var (
	branchCreateFields = changes.JSONFields(reflect.TypeOf(createBranchRequest{}))
	branchUpdateFields = changes.JSONFields(reflect.TypeOf(updateBranchRequest{}))
)

func (c BranchChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	branch, err := c.Repo(q).Lock(ctx, id)
	if err != nil || branch == nil {
		return nil, err
	}
	return changes.Encode(branch.Name(), toBranchResponse(branch))
}

func (c BranchChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, branchCreateFields, branchUpdateFields)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "description", "images")
}

func (c BranchChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createBranchRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateBranchInput(req)
		input.ID = id
		_, err := application.CreateBranch(ctx, repo, input)
		return err
	}

	branch, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if branch == nil {
		return apperr.NewNotFoundError("branch")
	}
	switch action {
	case changes.ActionUpdate:
		var req updateBranchRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err := application.UpdateBranch(ctx, repo, toUpdateBranchInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteBranch(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
