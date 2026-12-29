package presentation

import (
	"cmp"
	"context"
	"encoding/json"
	"reflect"
	"slices"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
	"github.com/u-huey/elc-go/internal/project/application"
	"github.com/u-huey/elc-go/internal/project/domain"
	"github.com/u-huey/elc-go/internal/project/infrastructure"
)

const ProjectEntity = "project"

type ProjectStore interface {
	domain.ProjectRepository
	Lock(ctx context.Context, id string) (*domain.ProjectWithRelations, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
}

func NewProjectStore(q db.Querier) ProjectStore {
	return infrastructure.NewPostgresProjectRepository(q)
}

type ProjectChanges struct {
	Repo func(db.Querier) ProjectStore
}

type projectSnapshot struct {
	projectResponse
	ProjectType any                    `json:"project_type,omitempty"`
	Services    any                    `json:"services,omitempty"`
	ServiceIDs  []string               `json:"service_ids"`
	Categories  []categoryConditionDTO `json:"categories"`
}

var (
	projectCreateFields = changes.JSONFields(reflect.TypeOf(createProjectRequest{}))
	projectUpdateFields = changes.JSONFields(reflect.TypeOf(updateProjectRequest{}))
)

func toProjectSnapshot(p *domain.ProjectWithRelations) projectSnapshot {
	serviceIDs := make([]string, len(p.Services))
	for i, s := range p.Services {
		serviceIDs[i] = s.ID
	}
	slices.Sort(serviceIDs)
	categories := make([]categoryConditionDTO, len(p.Categories))
	for i, c := range p.Categories {
		categories[i] = categoryConditionDTO{CategoryID: c.ID, Condition: c.Condition}
	}
	slices.SortFunc(categories, func(a, b categoryConditionDTO) int {
		return cmp.Or(cmp.Compare(a.CategoryID, b.CategoryID), cmp.Compare(a.Condition, b.Condition))
	})
	return projectSnapshot{projectResponse: toPlainProjectResponse(p.Project), ServiceIDs: serviceIDs, Categories: categories}
}

var projectClearable = []string{"project_type_id", "completed_at"}

func (c ProjectChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	project, err := c.Repo(q).Lock(ctx, id)
	if err != nil || project == nil {
		return nil, err
	}
	return changes.Encode(project.Title(), toProjectSnapshot(project))
}

func (c ProjectChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, projectCreateFields, projectUpdateFields, projectClearable...)
	if err != nil {
		return nil, err
	}
	out, err = changes.DropNulls(out, "description", "images", "service_ids", "categories", "topic_labels")
	if err != nil || action != changes.ActionCreate {
		return out, err
	}
	return changes.Complete(out, projectCreateFields)
}

func (c ProjectChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req createProjectRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c ProjectChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createProjectRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if string(req.Description) == "null" {
			req.Description = nil
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toCreateProjectInput(req)
		input.ID = id
		_, err := application.CreateProject(ctx, repo, input)
		return err
	}

	project, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if project == nil || project.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("project")
	}
	switch action {
	case changes.ActionUpdate:
		clearCompletedAt := changes.IsNull(payload, "completed_at")
		payload, err := changes.BlankNulls(payload, "project_type_id")
		if err != nil {
			return err
		}
		var req updateProjectRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toUpdateProjectInput(id, req)
		input.ClearCompletedAt = clearCompletedAt
		_, err = application.UpdateProject(ctx, repo, input)
		return err
	case changes.ActionDelete:
		return application.DeleteProject(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestoreProject(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
