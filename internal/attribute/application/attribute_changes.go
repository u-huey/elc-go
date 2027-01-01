package application

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/u-huey/elc-go/internal/attribute/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const AttributeEntity = "attribute_definition"

type AttributeStore interface {
	domain.AttributeDefinitionRepository
	Lock(ctx context.Context, id string) (*domain.AttributeDefinitionWithCategories, error)
}

type AttributeChanges struct {
	Repo func(db.Querier) AttributeStore
}

var (
	attributeCreateFields = changes.JSONFields(reflect.TypeOf(CreateAttributeDefinitionRequest{}))
	attributeUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateAttributeDefinitionRequest{}))
)

func (c AttributeChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	definition, err := c.Repo(q).Lock(ctx, id)
	if err != nil || definition == nil {
		return nil, err
	}
	return changes.Encode(definition.Name(), NewAttributeDefinitionView(definition))
}

func (c AttributeChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, attributeCreateFields, attributeUpdateFields)
}

func (c AttributeChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c AttributeChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateAttributeDefinitionRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateInput(req)
		input.ID = id
		if _, err := CreateAttributeDefinition(ctx, repo, input); err != nil {
			return err
		}
		return repo.AttachCategories(ctx, id, req.CategoryIDs)
	}

	definition, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if definition == nil || definition.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("attribute_definition")
	}
	switch action {
	case changes.ActionUpdate:
		var req UpdateAttributeDefinitionRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if _, err := UpdateAttributeDefinition(ctx, repo, toUpdateInput(id, req)); err != nil {
			return err
		}
		if req.CategoryIDs == nil {
			return nil
		}
		return SetAttributeDefinitionCategories(ctx, repo, id, *req.CategoryIDs)
	case changes.ActionDelete:
		return DeleteAttributeDefinition(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreAttributeDefinition(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
