package presentation

import (
	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/news/application"
	"github.com/u-huey/elc-go/internal/news/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type NewsHandler struct {
	repo    domain.NewsRepository
	changes *changesapplication.Service
}

func NewNewsHandler(repo domain.NewsRepository, changes *changesapplication.Service) *NewsHandler {
	return &NewsHandler{repo: repo, changes: changes}
}

func parseNewsFilter(r *http.Request) (domain.NewsFilter, error) {
	q := r.URL.Query()
	filter := domain.NewsFilter{
		Search:         q.Get("search"),
		IncludeDeleted: q.Get("include_deleted") == "true",
		SortBy:         q.Get("sort_by"),
		SortOrder:      q.Get("sort_order"),
	}
	if v := q.Get("category_id"); v != "" {
		filter.CategoryID = &v
	}
	if v := q.Get("exclude_id"); v != "" {
		filter.ExcludeID = &v
	}
	if v := q.Get("is_published"); v != "" {
		b := v == "true"
		filter.IsPublished = &b
	}

	limit, offset, err := httpserver.ParsePagination(r)
	if err != nil {
		return filter, err
	}
	filter.Limit = limit
	filter.Offset = offset
	return filter, nil
}

func (h *NewsHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseNewsFilter(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	items, err := application.GetNews(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toNewsResponseList(items))
}

func (h *NewsHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := parseNewsFilter(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	count, err := application.CountNews(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, countResponse{Count: count})
}

func (h *NewsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	n, err := application.GetNewsByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if n == nil || (!n.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("news"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toNewsResponse(n))
}

func (h *NewsHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	n, err := application.GetNewsBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if n == nil || (!n.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("news"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toNewsResponse(n))
}

func (h *NewsHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, NewsEntity, changes.ActionCreate, "")
}

func (h *NewsHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, NewsEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *NewsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, NewsEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *NewsHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, NewsEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateNewsInput(req createNewsRequest) domain.CreateNewsInput {
	return domain.CreateNewsInput{
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Images:          toImageAssetDomainList(req.Images),
		Content:         req.Content,
		Excerpt:         req.Excerpt,
		CategoryID:      req.CategoryID,
		IsPublished:     req.IsPublished,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
	}
}

func toUpdateNewsInput(id string, req updateNewsRequest) domain.UpdateNewsInput {
	return domain.UpdateNewsInput{
		ID:              id,
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Images:          toImageAssetDomainList(req.Images),
		Content:         req.Content,
		Excerpt:         req.Excerpt,
		CategoryID:      req.CategoryID,
		IsPublished:     req.IsPublished,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
	}
}
