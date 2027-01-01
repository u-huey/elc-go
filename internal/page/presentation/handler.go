package presentation

import (
	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/page/application"
	"github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type PageHandler struct {
	repo    domain.PageRepository
	changes *changesapplication.Service
}

func NewPageHandler(repo domain.PageRepository, changes *changesapplication.Service) *PageHandler {
	return &PageHandler{repo: repo, changes: changes}
}

func (h *PageHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.PageFilter{
		Search: r.URL.Query().Get("search"),
	}

	if isPubStr := r.URL.Query().Get("is_published"); isPubStr != "" {
		isPub, err := strconv.ParseBool(isPubStr)
		if err == nil {
			filter.IsPublished = &isPub
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil {
			filter.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err == nil {
			filter.Offset = offset
		}
	}

	if inclDelStr := r.URL.Query().Get("include_deleted"); inclDelStr != "" {
		inclDel, err := strconv.ParseBool(inclDelStr)
		if err == nil {
			filter.IncludeDeleted = inclDel
		}
	}

	pages, err := application.GetPages(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewPageViews(pages))
}

func (h *PageHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter := domain.PageFilter{
		Search: r.URL.Query().Get("search"),
	}

	if isPubStr := r.URL.Query().Get("is_published"); isPubStr != "" {
		isPub, err := strconv.ParseBool(isPubStr)
		if err == nil {
			filter.IsPublished = &isPub
		}
	}

	if inclDelStr := r.URL.Query().Get("include_deleted"); inclDelStr != "" {
		inclDel, err := strconv.ParseBool(inclDelStr)
		if err == nil {
			filter.IncludeDeleted = inclDel
		}
	}

	count, err := application.CountPages(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *PageHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, err := application.GetPageByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if p == nil || (!p.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("page"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewPageView(p))
}

func (h *PageHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	p, err := application.GetPageBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if p == nil || (!p.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("page"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewPageView(p))
}

func (h *PageHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, PageEntity, changes.ActionCreate, "")
}

func (h *PageHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, PageEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *PageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, PageEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *PageHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, PageEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}
