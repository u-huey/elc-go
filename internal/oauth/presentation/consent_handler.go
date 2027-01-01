package presentation

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

const maxApprovalBytes = 1 << 10

type ConsentHandler struct {
	consent *application.Consent
}

func NewConsentHandler(consent *application.Consent) *ConsentHandler {
	return &ConsentHandler{consent: consent}
}

func RegisterConsentRoutes(r chi.Router, h *ConsentHandler, verifier httpserver.TokenVerifier) {
	r.Group(func(r chi.Router) {
		r.Use(httpserver.RequireAuth(verifier))
		r.Get("/admin/mcp/requests/{id}", h.Show)
		r.Post("/admin/mcp/requests/{id}/approve", h.Approve)
		r.Post("/admin/mcp/requests/{id}/deny", h.Deny)
	})
}

type pendingRequest struct {
	ClientName   string    `json:"client_name"`
	RedirectHost string    `json:"redirect_host"`
	Scopes       []string  `json:"scopes"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (h *ConsentHandler) Show(w http.ResponseWriter, r *http.Request) {
	userID, _ := httpserver.UserIDFromContext(r.Context())
	request, err := h.consent.Pending(r.Context(), chi.URLParam(r, "id"), userID)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, pendingRequest{
		ClientName:   request.ClientName,
		RedirectHost: domain.RedirectHost(request.RedirectURI),
		Scopes:       request.Scopes,
		ExpiresAt:    request.ExpiresAt,
	})
}

type approval struct {
	AllowWrite bool `json:"allow_write"`
}

func (h *ConsentHandler) Approve(w http.ResponseWriter, r *http.Request) {
	var choice approval
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxApprovalBytes)).Decode(&choice)
	if err != nil && !errors.Is(err, io.EOF) {
		httpserver.WriteError(w, apperr.NewValidationError("body must be empty or {\"allow_write\": true}", nil))
		return
	}
	userID, _ := httpserver.UserIDFromContext(r.Context())
	redirectURL, err := h.consent.Approve(r.Context(), chi.URLParam(r, "id"), userID, choice.AllowWrite)
	writeRedirect(w, redirectURL, err)
}

func (h *ConsentHandler) Deny(w http.ResponseWriter, r *http.Request) {
	userID, _ := httpserver.UserIDFromContext(r.Context())
	redirectURL, err := h.consent.Deny(r.Context(), chi.URLParam(r, "id"), userID)
	writeRedirect(w, redirectURL, err)
}

func writeRedirect(w http.ResponseWriter, redirectURL string, err error) {
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"redirect_url": redirectURL})
}
