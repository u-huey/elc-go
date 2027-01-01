package presentation

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/contact/application"
	"github.com/u-huey/elc-go/internal/contact/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

// ContactHandler is the composition root for the contact module: it is the
// only place allowed to hold a concrete domain.ContactRepository and wire it
// into each application use case.
type ContactHandler struct {
	repo    domain.ContactRepository
	changes *changesapplication.Service
}

func NewContactHandler(repo domain.ContactRepository, changes *changesapplication.Service) *ContactHandler {
	return &ContactHandler{repo: repo, changes: changes}
}

func (h *ContactHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.ContactFilter{
		Type:   r.URL.Query().Get("type"),
		Search: r.URL.Query().Get("search"),
	}

	contacts, err := application.GetContacts(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewContactViews(contacts))
}

func (h *ContactHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	contact, err := application.GetContactByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if contact == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("contact"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewContactView(contact))
}

func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ContactEntity, changes.ActionCreate, "")
}

func (h *ContactHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, ContactEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *ContactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, ContactEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}
