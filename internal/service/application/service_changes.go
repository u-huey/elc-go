package application

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
	"github.com/u-huey/elc-go/internal/service/domain"
)

const ServiceEntity = "service"

type ServiceStore interface {
	domain.ServiceRepository
	Lock(ctx context.Context, id string) (*domain.ServiceWithRelations, error)
}

type ServiceChanges struct {
	Repo func(db.Querier) ServiceStore
}

var (
	serviceCreateFields = changes.JSONFields(reflect.TypeOf(CreateServiceRequest{}))
	serviceUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateServiceRequest{}))
)

func (c ServiceChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	service, err := c.Repo(q).Lock(ctx, id)
	if err != nil || service == nil {
		return nil, err
	}
	return changes.Encode(service.Title(), NewServiceView(service))
}

func (c ServiceChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, serviceCreateFields, serviceUpdateFields)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "content", "images", "labels", "topic_labels", "brief_prompts", "brief_fields", "category_ids")
}

func (c ServiceChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c ServiceChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateServiceRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toCreateServiceInput(req)
		input.ID = id
		_, err := CreateService(ctx, repo, input)
		return err
	}

	service, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if service == nil || service.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("service")
	}
	switch action {
	case changes.ActionUpdate:
		var req UpdateServiceRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		_, err := UpdateService(ctx, repo, toUpdateServiceInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteService(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreService(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
