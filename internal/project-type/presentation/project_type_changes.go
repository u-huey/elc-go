package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/project-type/application"
	"github.com/u-huey/elc-go/internal/project-type/domain"
	"github.com/u-huey/elc-go/internal/project-type/infrastructure"
)

const ProjectTypeEntity = "project_type"

type ProjectTypeStore interface {
	domain.ProjectTypeRepository
	Lock(ctx context.Context, id string) (*domain.ProjectType, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
	CategoryIDs(ctx context.Context, id string) ([]string, error)
	ProjectIDs(ctx context.Context, id string) ([]string, error)
}

func NewProjectTypeStore(q db.Querier) ProjectTypeStore {
	return infrastructure.NewPostgresProjectTypeRepository(q)
}

type ProjectTypeChanges struct {
	Repo func(db.Querier) ProjectTypeStore
}

type projectTypeSnapshot struct {
	projectTypeResponse
	Categories  any      `json:"categories,omitempty"`
	CategoryIDs []string `json:"category_ids"`
	ProjectIDs  []string `json:"project_ids"`
}

var (
	projectTypeCreateFields = changes.JSONFields(reflect.TypeOf(createProjectTypeRequest{}))
	projectTypeUpdateFields = changes.JSONFields(reflect.TypeOf(updateProjectTypeRequest{}))
)

var projectTypeClearable = []string{"image", "meta_title", "meta_description"}

func (c ProjectTypeChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	repo := c.Repo(q)
	projectType, err := repo.Lock(ctx, id)
	if err != nil || projectType == nil {
		return nil, err
	}
	categoryIDs, err := repo.CategoryIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	projectIDs, err := repo.ProjectIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	return changes.Encode(projectType.Name(), projectTypeSnapshot{
		projectTypeResponse: toBareProjectTypeResponse(projectType), CategoryIDs: categoryIDs, ProjectIDs: projectIDs,
	})
}

func (c ProjectTypeChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, projectTypeCreateFields, projectTypeUpdateFields, projectTypeClearable...)
	if err != nil {
		return nil, err
	}
	out, err = changes.DropNulls(out, "content", "category_ids")
	if err != nil || action != changes.ActionCreate {
		return out, err
	}
	return changes.Complete(out, projectTypeCreateFields)
}

func (c ProjectTypeChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req createProjectTypeRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c ProjectTypeChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createProjectTypeRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if string(req.Content) == "null" {
			req.Content = nil
		}
		input := toCreateProjectTypeInput(req)
		input.ID = id
		_, err := application.CreateProjectType(ctx, repo, input)
		return err
	}

	projectType, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if projectType == nil || projectType.IsDeleted() {
		return apperr.NewNotFoundError("project type")
	}
	switch action {
	case changes.ActionUpdate:
		payload, err := changes.BlankNulls(payload, projectTypeClearable...)
		if err != nil {
			return err
		}
		var req updateProjectTypeRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err = application.UpdateProjectType(ctx, repo, toUpdateProjectTypeInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteProjectType(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
