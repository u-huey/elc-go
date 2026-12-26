package presentation

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
)

// ProductLineHandler is deliberately a separate handler (own struct, own
// repository) from ProductHandler — ProductLine is a simple independent
// CRUD lookup, same shape as brand/category's handlers, not something that
// needs Product's richer filter/facet machinery.
type ProductLineHandler struct {
	repo    domain.ProductLineRepository
	changes *changesapplication.Service
}

func NewProductLineHandler(repo domain.ProductLineRepository, changes *changesapplication.Service) *ProductLineHandler {
	return &ProductLineHandler{repo: repo, changes: changes}
}

func (h *ProductLineHandler) List(w http.ResponseWriter, r *http.Request) {
	var brandID *string
	if v := r.URL.Query().Get("brand_id"); v != "" {
		brandID = &v
	}
	includeDeleted := r.URL.Query().Get("include_deleted") == "true"

	lines, err := application.ListProductLines(r.Context(), h.repo, brandID, includeDeleted)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toProductLineResponseList(lines))
}

func (h *ProductLineHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	l, err := application.GetProductLine(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if l == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("product line"))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toProductLineResponse(l))
}

func (h *ProductLineHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req application.ProductLineCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submit(w, r, changes.ActionCreate, req)
}

func (h *ProductLineHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req application.ProductLineUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submit(w, r, changes.ActionUpdate, req)
}

func (h *ProductLineHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionDelete, nil)
}

func (h *ProductLineHandler) Restore(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionRestore, nil)
}

func (h *ProductLineHandler) submit(w http.ResponseWriter, r *http.Request, action changes.Action, payload any) {
	changespresentation.Submit(w, r, h.changes, application.ProductLineEntity, action, chi.URLParam(r, "id"), payload)
}

func RegisterProductLineRoutes(r chi.Router, h *ProductLineHandler, verifier httpserver.TokenVerifier) {
	r.Route("/product-lines", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(httpserver.PublicReads(verifier, authdomain.CanWriteContent, false))
			r.Get("/", h.List)
			r.Get("/{id}", h.GetByID)
		})

		r.Group(func(r chi.Router) {
			r.Use(httpserver.RequireAuth(verifier))
			r.Use(httpserver.RequirePermission(authdomain.CanWriteContent))
			r.Post("/", h.Create)
			r.Put("/{id}", h.Update)
			r.Delete("/{id}", h.Delete)
			r.Post("/{id}/restore", h.Restore)
		})
	})
}
