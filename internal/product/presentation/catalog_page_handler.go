package presentation

import (
	"encoding/json"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
)

type catalogPageResponse struct {
	Content         json.RawMessage `json:"content"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func toCatalogPageResponse(p *domain.CatalogPage) catalogPageResponse {
	return catalogPageResponse{
		Content: p.Content(), MetaTitle: p.MetaTitle(), MetaDescription: p.MetaDescription(),
		UpdatedAt: p.UpdatedAt(),
	}
}

type updateCatalogPageRequest struct {
	Content         json.RawMessage `json:"content"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
}

type CatalogPageHandler struct {
	repo    domain.CatalogPageRepository
	changes *changesapplication.Service
}

func NewCatalogPageHandler(repo domain.CatalogPageRepository, changes *changesapplication.Service) *CatalogPageHandler {
	return &CatalogPageHandler{repo: repo, changes: changes}
}

func (h *CatalogPageHandler) Get(w http.ResponseWriter, r *http.Request) {
	p, err := application.GetCatalogPage(r.Context(), h.repo)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toCatalogPageResponse(p))
}

func (h *CatalogPageHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, CatalogPageEntity, changes.ActionUpdate, CatalogPageID)
}

func RegisterCatalogPageRoutes(r chi.Router, h *CatalogPageHandler, verifier httpserver.TokenVerifier) {
	r.Route("/catalog-page", func(r chi.Router) {
		r.Get("/", h.Get)

		r.Group(func(r chi.Router) {
			r.Use(httpserver.RequireAuth(verifier))
			r.Use(httpserver.RequirePermission(authdomain.CanWriteContent))
			r.Put("/", h.Update)
		})
	})
}
