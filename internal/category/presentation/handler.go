package presentation

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/category/application"
	"github.com/u-huey/elc-go/internal/category/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type CategoryHandler struct {
	repo    domain.CategoryRepository
	changes *changesapplication.Service
}

func NewCategoryHandler(repo domain.CategoryRepository, changes *changesapplication.Service) *CategoryHandler {
	return &CategoryHandler{repo: repo, changes: changes}
}

func filterFromQuery(r *http.Request) (domain.CategoryFilter, error) {
	filter := domain.CategoryFilter{
		Search:         r.URL.Query().Get("search"),
		GroupID:        r.URL.Query().Get("group_id"),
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

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromQuery(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	categories, err := application.GetCategories(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toCategoryResponseList(categories, httpserver.HasRole(r, authdomain.CanWriteContent)))
}

func (h *CategoryHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromQuery(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	count, err := application.CountCategories(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	c, err := application.GetCategoryByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if c == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("category"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toCategoryResponse(c, httpserver.HasRole(r, authdomain.CanWriteContent)))
}

func (h *CategoryHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	c, err := application.GetCategoryBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if c == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("category"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toCategoryResponse(c, httpserver.HasRole(r, authdomain.CanWriteContent)))
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, CategoryEntity, changes.ActionCreate, "")
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, CategoryEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, CategoryEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *CategoryHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, CategoryEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateCategoryInput(req createCategoryRequest) domain.CreateCategoryInput {
	return domain.CreateCategoryInput{
		Name:            req.Name,
		Slug:            req.Slug,
		GroupID:         req.GroupID,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}

func toUpdateCategoryInput(id string, req updateCategoryRequest) domain.UpdateCategoryInput {
	return domain.UpdateCategoryInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		GroupID:         req.GroupID,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}
