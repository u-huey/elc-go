package presentation

import (
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/hp-page/application"
	"github.com/u-huey/elc-go/internal/hp-page/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type HpPageHandler struct {
	repo    domain.HpPageRepository
	changes *changesapplication.Service
}

func NewHpPageHandler(repo domain.HpPageRepository, changes *changesapplication.Service) *HpPageHandler {
	return &HpPageHandler{repo: repo, changes: changes}
}

func (h *HpPageHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.HpPageFilter{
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

	pages, err := application.GetHpPages(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toHpPageResponseList(pages))
}

func (h *HpPageHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	p, err := application.GetHpPageByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if p == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("hp_page"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toHpPageResponse(p))
}

func (h *HpPageHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	p, err := application.GetHpPageBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if p == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("hp_page"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toHpPageResponse(p))
}

func (h *HpPageHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, HpPageEntity, changes.ActionCreate, "")
}

func (h *HpPageHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, HpPageEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *HpPageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, HpPageEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *HpPageHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, HpPageEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateHpPageInput(req createHpPageRequest) domain.CreateHpPageInput {
	return domain.CreateHpPageInput{
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		AttributeCode:   req.AttributeCode,
		AttributeValues: req.AttributeValues,
		CategoryIDs:     req.CategoryIDs,
		BrandIDs:        req.BrandIDs,
	}
}

func toUpdateHpPageInput(id string, req updateHpPageRequest) domain.UpdateHpPageInput {
	return domain.UpdateHpPageInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		AttributeCode:   req.AttributeCode,
		AttributeValues: req.AttributeValues,
		CategoryIDs:     req.CategoryIDs,
		BrandIDs:        req.BrandIDs,
	}
}
