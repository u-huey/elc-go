package presentation

import (
	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/service/application"
	"github.com/u-huey/elc-go/internal/service/domain"
)

type ServiceHandler struct {
	repo    domain.ServiceRepository
	changes *changesapplication.Service
}

func NewServiceHandler(repo domain.ServiceRepository, changes *changesapplication.Service) *ServiceHandler {
	return &ServiceHandler{repo: repo, changes: changes}
}

func parseServiceFilter(r *http.Request) (domain.ServiceFilter, error) {
	filter := domain.ServiceFilter{
		Search:         r.URL.Query().Get("search"),
		IncludeDeleted: r.URL.Query().Get("include_deleted") == "true",
	}
	if v := r.URL.Query().Get("is_published"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return filter, err
		}
		filter.IsPublished = &b
	}
	return filter, nil
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseServiceFilter(r)
	if err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid query params", nil))
		return
	}

	services, err := application.GetServices(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toServiceResponseList(services))
}

func (h *ServiceHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := parseServiceFilter(r)
	if err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid query params", nil))
		return
	}

	count, err := application.CountServices(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *ServiceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	s, err := application.GetServiceByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if s == nil || (!s.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("service"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toServiceResponse(s))
}

func (h *ServiceHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	s, err := application.GetServiceBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if s == nil || (!s.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("service"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toServiceResponse(s))
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ServiceEntity, changes.ActionCreate, "")
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ServiceEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ServiceEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *ServiceHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ServiceEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func toCreateServiceInput(req createServiceRequest) domain.CreateServiceInput {
	return domain.CreateServiceInput{
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Labels:          req.Labels,
		Line:            req.Line,
		BriefPrompts:    req.BriefPrompts,
		BriefFields:     toBriefFieldDomainList(req.BriefFields),
		CategoryIDs:     req.CategoryIDs,
		Description:     req.Description,
		Content:         req.Content,
		Images:          toImageAssetDomainList(req.Images),
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
	}
}

func toUpdateServiceInput(id string, req updateServiceRequest) domain.UpdateServiceInput {
	return domain.UpdateServiceInput{
		ID:              id,
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Labels:          req.Labels,
		Line:            req.Line,
		BriefPrompts:    req.BriefPrompts,
		BriefFields:     toBriefFieldDomainList(req.BriefFields),
		CategoryIDs:     req.CategoryIDs,
		Description:     req.Description,
		Content:         req.Content,
		Images:          toImageAssetDomainList(req.Images),
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
	}
}
