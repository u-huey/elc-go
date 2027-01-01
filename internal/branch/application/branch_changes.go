package application

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/u-huey/elc-go/internal/branch/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const BranchEntity = "branch"

type BranchStore interface {
	domain.BranchRepository
	Lock(ctx context.Context, id string) (*domain.Branch, error)
}

type BranchChanges struct {
	Repo func(db.Querier) BranchStore
}

var (
	branchCreateFields = changes.JSONFields(reflect.TypeOf(CreateBranchRequest{}))
	branchUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateBranchRequest{}))
)

func (c BranchChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	branch, err := c.Repo(q).Lock(ctx, id)
	if err != nil || branch == nil {
		return nil, err
	}
	return changes.Encode(branch.Name(), NewBranchView(branch))
}

func (c BranchChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, branchCreateFields, branchUpdateFields)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "description", "images")
}

func (c BranchChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c BranchChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateBranchRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateBranchInput(req)
		input.ID = id
		_, err := CreateBranch(ctx, repo, input)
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
		var req UpdateBranchRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err := UpdateBranch(ctx, repo, toUpdateBranchInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteBranch(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
