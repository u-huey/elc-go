package application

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
	"github.com/u-huey/elc-go/internal/project/domain"
)

const ProjectEntity = "project"

type ProjectStore interface {
	domain.ProjectRepository
	Lock(ctx context.Context, id string) (*domain.ProjectWithRelations, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
}

type ProjectChanges struct {
	Repo func(db.Querier) ProjectStore
}

type projectSnapshot struct {
	ProjectView
	ProjectType any                    `json:"project_type,omitempty"`
	Services    any                    `json:"services,omitempty"`
	ServiceIDs  []string               `json:"service_ids"`
	Categories  []CategoryConditionDTO `json:"categories"`
}

var (
	projectCreateFields = changes.JSONFields(reflect.TypeOf(CreateProjectRequest{}))
	projectUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateProjectRequest{}))
)

func toProjectSnapshot(p *domain.ProjectWithRelations) projectSnapshot {
	serviceIDs := make([]string, len(p.Services))
	for i, s := range p.Services {
		serviceIDs[i] = s.ID
	}
	slices.Sort(serviceIDs)
	categories := make([]CategoryConditionDTO, len(p.Categories))
	for i, c := range p.Categories {
		categories[i] = CategoryConditionDTO{CategoryID: c.ID, Condition: c.Condition}
	}
	slices.SortFunc(categories, func(a, b CategoryConditionDTO) int {
		return cmp.Or(cmp.Compare(a.CategoryID, b.CategoryID), cmp.Compare(a.Condition, b.Condition))
	})
	return projectSnapshot{ProjectView: newPlainProjectView(p.Project), ServiceIDs: serviceIDs, Categories: categories}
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

func (c ProjectChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	patch, err := withWholeFacts(base, patch)
	if err != nil {
		return nil, err
	}
	return changes.MergePayload(c, action, base, patch)
}

func withWholeFacts(base, patch json.RawMessage) (json.RawMessage, error) {
	var sent map[string]json.RawMessage
	if err := changes.Decode(patch, &sent); err != nil {
		return nil, err
	}
	if sent["facts"] == nil || changes.IsNull(patch, "facts") {
		return patch, nil
	}
	var current struct {
		Facts *FactsDTO `json:"facts"`
	}
	if err := changes.Decode(base, &current); err != nil {
		return nil, err
	}
	if current.Facts == nil {
		return nil, apperr.NewValidationError("bản gốc thiếu facts, không đắp từng ô được", nil)
	}
	if err := changes.Decode(sent["facts"], current.Facts); err != nil {
		return nil, err
	}
	whole, err := json.Marshal(current.Facts)
	if err != nil {
		return nil, err
	}
	sent["facts"] = whole
	return json.Marshal(sent)
}

func (c ProjectChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req CreateProjectRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c ProjectChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateProjectRequest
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
		_, err := CreateProject(ctx, repo, input)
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
		var req UpdateProjectRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toUpdateProjectInput(id, req)
		input.ClearCompletedAt = clearCompletedAt
		_, err = UpdateProject(ctx, repo, input)
		return err
	case changes.ActionDelete:
		return DeleteProject(ctx, repo, id)
	case changes.ActionRestore:
		return RestoreProject(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
