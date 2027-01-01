package presentation

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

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
		r.Post("/admin/mcp/requests/{id}/approve", h.decide(h.consent.Approve))
		r.Post("/admin/mcp/requests/{id}/deny", h.decide(h.consent.Deny))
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

func (h *ConsentHandler) decide(answer func(ctx context.Context, id, userID string) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := httpserver.UserIDFromContext(r.Context())
		redirectURL, err := answer(r.Context(), chi.URLParam(r, "id"), userID)
		if err != nil {
			httpserver.WriteError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"redirect_url": redirectURL})
	}
}
