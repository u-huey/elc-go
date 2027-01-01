package presentation

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type ConnectionHandler struct {
	connections *application.Connections
}

func NewConnectionHandler(connections *application.Connections) *ConnectionHandler {
	return &ConnectionHandler{connections: connections}
}

func RegisterConnectionRoutes(r chi.Router, h *ConnectionHandler, verifier httpserver.TokenVerifier) {
	r.Group(func(r chi.Router) {
		r.Use(httpserver.RequireAuth(verifier))
		r.Get("/admin/mcp/connections", h.List)
		r.Delete("/admin/mcp/connections/{id}", h.Disconnect)
	})
}

type connectionItem struct {
	ID           string     `json:"id"`
	ClientName   string     `json:"client_name"`
	RedirectHost string     `json:"redirect_host"`
	Scopes       []string   `json:"scopes"`
	UserName     string     `json:"user_name"`
	Role         string     `json:"role"`
	Mine         bool       `json:"mine"`
	CreatedAt    time.Time  `json:"created_at"`
	LastUsedAt   *time.Time `json:"last_used_at"`
}

type connectionList struct {
	Items []connectionItem `json:"items"`
}

func (h *ConnectionHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := httpserver.UserIDFromContext(r.Context())
	connections, err := h.connections.List(r.Context(), userID)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	items := make([]connectionItem, len(connections))
	for i, c := range connections {
		items[i] = connectionItem(c)
	}
	httpserver.WriteJSON(w, http.StatusOK, connectionList{Items: items})
}

func (h *ConnectionHandler) Disconnect(w http.ResponseWriter, r *http.Request) {
	userID, _ := httpserver.UserIDFromContext(r.Context())
	if err := h.connections.Disconnect(r.Context(), chi.URLParam(r, "id"), userID); err != nil {
		httpserver.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
