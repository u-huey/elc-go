package presentation

import (
	"encoding/json"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"net/http"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/faq/application"
	"github.com/u-huey/elc-go/internal/faq/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type FAQHandler struct {
	repo    domain.FAQRepository
	changes *changesapplication.Service
}

func NewFAQHandler(repo domain.FAQRepository, changes *changesapplication.Service) *FAQHandler {
	return &FAQHandler{repo: repo, changes: changes}
}

// List is the public read for one owner — published FAQs only, ordered for
// display. Feeds both the visible accordion and the FAQPage JSON-LD block
// on the same page (see shared/lib/seo-schema.ts's getFAQPage on the
// frontend) — same data, two renderings.
func (h *FAQHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.FAQFilter{
		OwnerType:     domain.OwnerType(chi.URLParam(r, "ownerType")),
		OwnerID:       chi.URLParam(r, "ownerID"),
		PublishedOnly: true,
		LiveOwnerOnly: !httpserver.HasRole(r, authdomain.CanWriteContent),
	}
	if !filter.OwnerType.IsValid() {
		httpserver.WriteError(w, apperr.NewValidationError("validation failed", map[string][]string{
			"ownerType": {"invalid owner type"},
		}))
		return
	}

	faqs, err := application.GetFAQsByOwner(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toFAQResponseList(faqs))
}

// AdminListByOwner is the staff-only read for one owner's FAQ management
// screen — everything, including unpublished drafts.
func (h *FAQHandler) AdminListByOwner(w http.ResponseWriter, r *http.Request) {
	filter := domain.FAQFilter{
		OwnerType:     domain.OwnerType(chi.URLParam(r, "ownerType")),
		OwnerID:       chi.URLParam(r, "ownerID"),
		PublishedOnly: false,
	}
	if !filter.OwnerType.IsValid() {
		httpserver.WriteError(w, apperr.NewValidationError("validation failed", map[string][]string{
			"ownerType": {"invalid owner type"},
		}))
		return
	}

	faqs, err := application.GetFAQsByOwner(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toFAQResponseList(faqs))
}

func (h *FAQHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, FAQEntity, changes.ActionCreate, "")
}

func (h *FAQHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, FAQEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *FAQHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, FAQEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *FAQHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	payload := faqOrderRequest{OwnerType: chi.URLParam(r, "ownerType"), IDs: req.IDs}
	changespresentation.Submit(w, r, h.changes, FAQOrderEntity, changes.ActionUpdate, chi.URLParam(r, "ownerID"), payload)
}

func toCreateFAQInput(req createFAQRequest) domain.CreateFAQInput {
	return domain.CreateFAQInput{
		OwnerType:   domain.OwnerType(req.OwnerType),
		OwnerID:     req.OwnerID,
		Question:    req.Question,
		Answer:      req.Answer,
		OrderIndex:  req.OrderIndex,
		IsPublished: req.IsPublished,
	}
}

func toUpdateFAQInput(id string, req updateFAQRequest) domain.UpdateFAQInput {
	return domain.UpdateFAQInput{
		ID:          id,
		Question:    req.Question,
		Answer:      req.Answer,
		OrderIndex:  req.OrderIndex,
		IsPublished: req.IsPublished,
	}
}
