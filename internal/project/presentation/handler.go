package presentation

import (
	"context"
	"encoding/json"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/project/application"
	"github.com/u-huey/elc-go/internal/project/domain"
)

type ProjectHandler struct {
	repo    domain.ProjectRepository
	changes *changesapplication.Service
}

func NewProjectHandler(repo domain.ProjectRepository, changes *changesapplication.Service) *ProjectHandler {
	return &ProjectHandler{repo: repo, changes: changes}
}

// isStaff reports whether the request carries a valid staff token (see
// httpserver.OptionalAuth on the read routes). Everyone else is a visitor.
func isStaff(r *http.Request) bool {
	role, _ := httpserver.RoleFromContext(r.Context())
	return authdomain.CanWriteContent(role)
}

// publicFilter pins a visitor's query to published, non-deleted rows no matter
// what the query string asked for: these routes are unauthenticated, so
// is_published/include_deleted are only honoured for staff.
func publicFilter(filter domain.ProjectFilter) domain.ProjectFilter {
	published := true
	filter.IsPublished = &published
	filter.IncludeDeleted = false
	return filter
}

func parseProjectFilter(r *http.Request) (domain.ProjectFilter, error) {
	q := r.URL.Query()
	filter := domain.ProjectFilter{
		Search:         q.Get("search"),
		IncludeDeleted: q.Get("include_deleted") == "true",
		OrderBy:        q.Get("order_by"),
		OrderDirection: q.Get("order_direction"),
	}
	if v := q.Get("project_type_id"); v != "" {
		filter.ProjectTypeID = &v
	}
	if v := q.Get("category_slug"); v != "" {
		filter.CategorySlug = &v
	}
	if v := q.Get("category_slugs"); v != "" {
		filter.CategorySlugs = strings.Split(v, ",")
	}
	if v := q.Get("service_slug"); v != "" {
		filter.ServiceSlug = &v
	}
	if v := q.Get("service_slugs"); v != "" {
		filter.ServiceSlugs = strings.Split(v, ",")
	}
	if v := q.Get("exclude_id"); v != "" {
		filter.ExcludeID = &v
	}
	if v := q.Get("is_published"); v != "" {
		b := v == "true"
		filter.IsPublished = &b
	}
	if v := q.Get("is_featured"); v != "" {
		b := v == "true"
		filter.IsFeatured = &b
	}
	limit, offset, err := httpserver.ParsePagination(r)
	if err != nil {
		return filter, err
	}
	filter.Limit = limit
	filter.Offset = offset
	return filter, nil
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseProjectFilter(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	staff := isStaff(r)
	if !staff {
		filter = publicFilter(filter)
	}

	projects, err := application.GetProjects(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProjectResponseList(projects, staff))
}

func (h *ProjectHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := parseProjectFilter(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	if !isStaff(r) {
		filter = publicFilter(filter)
	}

	count, err := application.CountProjects(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, countResponse{Count: count})
}

func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	p, err := application.GetProjectByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	h.writeProject(w, r, p)
}

// writeProject answers a single-project read: drafts are invisible (404) to
// visitors, and the response shape depends on who is asking.
func (h *ProjectHandler) writeProject(w http.ResponseWriter, r *http.Request, p *domain.ProjectWithRelations) {
	staff := isStaff(r)
	if p == nil || (!staff && !p.IsPublished()) {
		httpserver.WriteError(w, apperr.NewNotFoundError("project"))
		return
	}
	if staff {
		httpserver.WriteJSON(w, http.StatusOK, toAdminProjectResponse(p))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toProjectResponse(p))
}

func (h *ProjectHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	p, err := application.GetProjectBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	h.writeProject(w, r, p)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ProjectEntity, changes.ActionCreate, "")
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ProjectEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ProjectEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *ProjectHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ProjectEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

type updateOrderRequest struct {
	OrderIndex int `json:"order_index"`
}

func (h *ProjectHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	var req updateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submitField(w, r, "order_index", req.OrderIndex)
}

type toggleRequest struct {
	Value bool `json:"value"`
}

func (h *ProjectHandler) TogglePublish(w http.ResponseWriter, r *http.Request) {
	h.submitToggle(w, r, "is_published")
}

func (h *ProjectHandler) ToggleFeatured(w http.ResponseWriter, r *http.Request) {
	h.submitToggle(w, r, "is_featured")
}

func (h *ProjectHandler) submitToggle(w http.ResponseWriter, r *http.Request, field string) {
	var req toggleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submitField(w, r, field, req.Value)
}

func (h *ProjectHandler) submitField(w http.ResponseWriter, r *http.Request, field string, value any) {
	id := chi.URLParam(r, "id")
	payload, err := h.pendingUpdate(r.Context(), id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	payload[field] = value
	changespresentation.Submit(w, r, h.changes, ProjectEntity, changes.ActionUpdate, id, payload)
}

func (h *ProjectHandler) pendingUpdate(ctx context.Context, id string) (map[string]any, error) {
	payload := map[string]any{}
	if uuid.Validate(id) != nil {
		return nil, apperr.NewValidationError("id sai định dạng", nil)
	}
	open, err := h.changes.Open(ctx, ProjectEntity, id)
	if err != nil || open == nil {
		return payload, err
	}
	if open.Action != changes.ActionUpdate {
		return nil, apperr.NewConflictError("dự án đang có yêu cầu tạo, xoá hoặc khôi phục chờ duyệt")
	}
	return payload, changes.Decode(open.Payload, &payload)
}

func (h *ProjectHandler) GetAdjacent(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	currentID := q.Get("current_id")
	if currentID == "" {
		httpserver.WriteError(w, apperr.NewValidationError("current_id query param is required", nil))
		return
	}
	var projectTypeID *string
	if v := q.Get("project_type_id"); v != "" {
		projectTypeID = &v
	}

	prev, next, err := application.GetAdjacentProjects(r.Context(), h.repo, projectTypeID, currentID)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, adjacentProjectsResponse{
		Prev: toAdjacentProjectResponse(prev),
		Next: toAdjacentProjectResponse(next),
	})
}

func (h *ProjectHandler) GetCategoriesByProjectType(w http.ResponseWriter, r *http.Request) {
	projectTypeID := chi.URLParam(r, "projectTypeId")

	categories, err := application.GetCategoriesByProjectTypeID(r.Context(), h.repo, projectTypeID)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toCategoryRefResponseList(categories))
}

func toCreateProjectInput(req createProjectRequest) domain.CreateProjectInput {
	return domain.CreateProjectInput{
		TopicLabels:       req.TopicLabels,
		Title:             req.Title,
		ShortTitle:        req.ShortTitle,
		TitleAlign:        req.TitleAlign,
		Slug:              req.Slug,
		Description:       req.Description,
		Images:            toImageAssetDomainList(req.Images),
		IsFeatured:        req.IsFeatured,
		IsPublished:       req.IsPublished,
		MetaTitle:         req.MetaTitle,
		MetaDescription:   req.MetaDescription,
		OrderIndex:        req.OrderIndex,
		ProjectTypeID:     req.ProjectTypeID,
		ServiceIDs:        req.ServiceIDs,
		Categories:        toCategoryConditionDomainList(req.Categories),
		ClientName:        req.ClientName,
		Location:          req.Location,
		CompletedAt:       req.CompletedAt,
		TestimonialQuote:  req.TestimonialQuote,
		TestimonialAuthor: req.TestimonialAuthor,
		Facts:             req.Facts.toDomain(),
	}
}

func toUpdateProjectInput(id string, req updateProjectRequest) domain.UpdateProjectInput {
	input := domain.UpdateProjectInput{
		ID:                id,
		TopicLabels:       req.TopicLabels,
		Title:             req.Title,
		ShortTitle:        req.ShortTitle,
		TitleAlign:        req.TitleAlign,
		Slug:              req.Slug,
		Description:       req.Description,
		Images:            toImageAssetDomainList(req.Images),
		IsFeatured:        req.IsFeatured,
		IsPublished:       req.IsPublished,
		MetaTitle:         req.MetaTitle,
		MetaDescription:   req.MetaDescription,
		OrderIndex:        req.OrderIndex,
		ProjectTypeID:     req.ProjectTypeID,
		ServiceIDs:        req.ServiceIDs,
		Categories:        toCategoryConditionDomainPtr(req.Categories),
		ClientName:        req.ClientName,
		Location:          req.Location,
		CompletedAt:       req.CompletedAt,
		TestimonialQuote:  req.TestimonialQuote,
		TestimonialAuthor: req.TestimonialAuthor,
	}
	if req.Facts != nil {
		facts := req.Facts.toDomain()
		input.Facts = &facts
	}
	return input
}
