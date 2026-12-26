package presentation

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/brand/application"
	"github.com/u-huey/elc-go/internal/brand/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type BrandHandler struct {
	repo    domain.BrandRepository
	changes *changesapplication.Service
}

func NewBrandHandler(repo domain.BrandRepository, changes *changesapplication.Service) *BrandHandler {
	return &BrandHandler{repo: repo, changes: changes}
}

func (h *BrandHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.BrandFilter{
		Search:         r.URL.Query().Get("search"),
		IncludeDeleted: r.URL.Query().Get("include_deleted") == "true",
	}
	limit, offset, err := httpserver.ParsePagination(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	filter.Limit = limit
	filter.Offset = offset

	brands, err := application.GetBrands(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toBrandResponseList(brands))
}

func (h *BrandHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	b, err := application.GetBrandByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if b == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("brand"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toBrandResponse(b))
}

func (h *BrandHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	b, err := application.GetBrandBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if b == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("brand"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toBrandResponse(b))
}

func (h *BrandHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, BrandEntity, changes.ActionCreate, "")
}

func (h *BrandHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, BrandEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *BrandHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, BrandEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *BrandHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, BrandEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateBrandInput(req createBrandRequest) domain.CreateBrandInput {
	return domain.CreateBrandInput{
		Name:            req.Name,
		Slug:            req.Slug,
		LogoURL:         req.LogoURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		WarrantyPolicy:  req.WarrantyPolicy,
	}
}

func toUpdateBrandInput(id string, req updateBrandRequest) domain.UpdateBrandInput {
	return domain.UpdateBrandInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		LogoURL:         req.LogoURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		WarrantyPolicy:  req.WarrantyPolicy,
	}
}
