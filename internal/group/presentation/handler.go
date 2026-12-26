package presentation

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/group/application"
	"github.com/u-huey/elc-go/internal/group/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type GroupHandler struct {
	repo    domain.GroupRepository
	changes *changesapplication.Service
}

func NewGroupHandler(repo domain.GroupRepository, changes *changesapplication.Service) *GroupHandler {
	return &GroupHandler{repo: repo, changes: changes}
}

func (h *GroupHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.GroupFilter{
		Search:         r.URL.Query().Get("search"),
		IncludeDeleted: r.URL.Query().Get("include_deleted") == "true",
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			httpserver.WriteError(w, apperr.NewValidationError("invalid limit query param", nil))
			return
		}
		filter.Limit = limit
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			httpserver.WriteError(w, apperr.NewValidationError("invalid offset query param", nil))
			return
		}
		filter.Offset = offset
	}

	groups, err := application.GetGroups(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toGroupResponseList(groups))
}

func (h *GroupHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	g, err := application.GetGroupByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if g == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("group"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toGroupResponse(g))
}

func (h *GroupHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	g, err := application.GetGroupBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if g == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("group"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toGroupResponse(g))
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, GroupEntity, changes.ActionCreate, "")
}

func (h *GroupHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, GroupEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *GroupHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, GroupEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *GroupHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, GroupEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateGroupInput(req createGroupRequest) domain.CreateGroupInput {
	return domain.CreateGroupInput{
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}

func toUpdateGroupInput(id string, req updateGroupRequest) domain.UpdateGroupInput {
	return domain.UpdateGroupInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}
