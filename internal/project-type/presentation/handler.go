package presentation

import (
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/project-type/application"
	"github.com/u-huey/elc-go/internal/project-type/domain"
)

type ProjectTypeHandler struct {
	repo    domain.ProjectTypeRepository
	changes *changesapplication.Service
}

func NewProjectTypeHandler(repo domain.ProjectTypeRepository, changes *changesapplication.Service) *ProjectTypeHandler {
	return &ProjectTypeHandler{repo: repo, changes: changes}
}

func filterFromQuery(r *http.Request) (domain.ProjectTypeFilter, error) {
	filter := domain.ProjectTypeFilter{
		Search:         r.URL.Query().Get("search"),
		IncludeDeleted: r.URL.Query().Get("include_deleted") == "true",
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			return filter, apperr.NewValidationError("invalid limit query param", nil)
		}
		filter.Limit = limit
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			return filter, apperr.NewValidationError("invalid offset query param", nil)
		}
		filter.Offset = offset
	}
	return filter, nil
}

func (h *ProjectTypeHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromQuery(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	projectTypes, err := application.GetProjectTypes(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProjectTypeResponseList(projectTypes, httpserver.HasRole(r, authdomain.CanWriteContent)))
}

func (h *ProjectTypeHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromQuery(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	count, err := application.CountProjectTypes(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *ProjectTypeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	pt, err := application.GetProjectTypeByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if pt == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("project type"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProjectTypeResponse(pt, httpserver.HasRole(r, authdomain.CanWriteContent)))
}

func (h *ProjectTypeHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ProjectTypeEntity, changes.ActionCreate, "")
}

func (h *ProjectTypeHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ProjectTypeEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *ProjectTypeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ProjectTypeEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func toCreateProjectTypeInput(req createProjectTypeRequest) domain.CreateProjectTypeInput {
	return domain.CreateProjectTypeInput{
		Name:            req.Name,
		Slug:            req.Slug,
		Image:           req.Image,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		CategoryIDs:     req.CategoryIDs,
	}
}

func toUpdateProjectTypeInput(id string, req updateProjectTypeRequest) domain.UpdateProjectTypeInput {
	return domain.UpdateProjectTypeInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		Image:           req.Image,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		CategoryIDs:     req.CategoryIDs,
	}
}
