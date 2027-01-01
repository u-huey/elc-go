package application

import (
	"context"
	"encoding/json"
	"reflect"

	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
	"github.com/u-huey/elc-go/internal/product/domain"
)

type ProductChanges struct {
	Repo       func(db.Querier) domain.ProductRepository
	Attributes func(db.Querier) attributedomain.AttributeDefinitionRepository
}

func (p ProductChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	product, err := p.Repo(q).Lock(ctx, id)
	if err != nil || product == nil {
		return nil, err
	}
	data, err := json.Marshal(toProductSnapshot(product))
	if err != nil {
		return nil, err
	}
	return &changes.Snapshot{Title: product.Name(), Data: data}, nil
}

func (p ProductChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	var known map[string]reflect.Type
	switch action {
	case changes.ActionCreate:
		known = createRequestFields
	case changes.ActionUpdate:
		known = updateRequestFields
	default:
		return nil, nil
	}
	return changes.Canonical(payload, known)
}

func (p ProductChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	merged, err := changes.MergePayload(p, action, base, patch)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(merged, "description")
}

func (p ProductChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := p.Repo(q)
	if action == changes.ActionCreate {
		input, err := decodeCreatePayload(payload)
		if err != nil {
			return apperr.NewValidationError("dữ liệu yêu cầu sai định dạng", nil)
		}
		if err := topiclabel.CheckOwn(input.TopicLabels); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, input.TopicLabels); err != nil {
			return err
		}
		input.ApprovedID = id
		_, err = CreateProduct(ctx, repo, p.Attributes(q), input)
		return err
	}

	existing, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil || existing.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("product")
	}
	switch action {
	case changes.ActionUpdate:
		input, err := decodeUpdatePayload(id, payload)
		if err != nil {
			return apperr.NewValidationError("dữ liệu yêu cầu sai định dạng", nil)
		}
		if err := topiclabel.CheckOwn(input.TopicLabels); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, input.TopicLabels); err != nil {
			return err
		}
		_, err = UpdateProduct(ctx, repo, p.Attributes(q), input)
		return err
	case changes.ActionDelete:
		return DeleteProduct(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreProduct(ctx, repo, id)
	case changes.ActionArchive:
		_, err = ArchiveProduct(ctx, repo, id)
		return err
	case changes.ActionUnarchive:
		_, err = UnarchiveProduct(ctx, repo, id)
		return err
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
