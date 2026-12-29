package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
	"github.com/u-huey/elc-go/internal/service/application"
	"github.com/u-huey/elc-go/internal/service/domain"
	"github.com/u-huey/elc-go/internal/service/infrastructure"
)

const ServiceEntity = "service"

type ServiceStore interface {
	domain.ServiceRepository
	Lock(ctx context.Context, id string) (*domain.ServiceWithRelations, error)
}

func NewServiceStore(q db.Querier) ServiceStore {
	return infrastructure.NewPostgresServiceRepository(q)
}

type ServiceChanges struct {
	Repo func(db.Querier) ServiceStore
}

var (
	serviceCreateFields = changes.JSONFields(reflect.TypeOf(createServiceRequest{}))
	serviceUpdateFields = changes.JSONFields(reflect.TypeOf(updateServiceRequest{}))
)

func (c ServiceChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	service, err := c.Repo(q).Lock(ctx, id)
	if err != nil || service == nil {
		return nil, err
	}
	return changes.Encode(service.Title(), toServiceResponse(service))
}

func (c ServiceChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, serviceCreateFields, serviceUpdateFields)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "content", "images", "labels", "topic_labels", "brief_prompts", "brief_fields", "category_ids")
}

func (c ServiceChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createServiceRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toCreateServiceInput(req)
		input.ID = id
		_, err := application.CreateService(ctx, repo, input)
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
		var req updateServiceRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		_, err := application.UpdateService(ctx, repo, toUpdateServiceInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteService(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestoreService(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
