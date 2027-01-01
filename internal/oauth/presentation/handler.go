package presentation

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/platform/ratelimit"
)

const (
	maxRegistrationBytes = 16 << 10
	registrationsPerHour = 20
	authorizesPerWindow  = 10
	authorizeWindow      = 10 * time.Minute
)

type Handler struct {
	config           application.Config
	clients          *application.Clients
	authorize        *application.Authorize
	tokens           *application.Tokens
	registerLimiter  *ratelimit.Limiter
	authorizeLimiter *ratelimit.Limiter
}

func NewHandler(config application.Config, clients *application.Clients, authorize *application.Authorize, tokens *application.Tokens) *Handler {
	return &Handler{
		config:           config,
		clients:          clients,
		authorize:        authorize,
		tokens:           tokens,
		registerLimiter:  ratelimit.New(registrationsPerHour, time.Hour),
		authorizeLimiter: ratelimit.New(authorizesPerWindow, authorizeWindow),
	}
}

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Get("/.well-known/oauth-protected-resource", h.ProtectedResource)
	r.Get("/.well-known/oauth-protected-resource/mcp", h.ProtectedResource)
	r.Get("/.well-known/oauth-authorization-server", h.AuthorizationServer)
	r.Post("/oauth/register", h.Register)
	r.Get("/oauth/authorize", h.Authorize)
	r.Post("/oauth/token", h.Token)
}

func (h *Handler) ProtectedResource(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, protectedResource{
		Resource:             h.config.Resource(),
		ResourceName:         "Điện máy ELC",
		AuthorizationServers: []string{h.config.PublicURL},
		Scopes:               h.config.Scopes(),
		BearerMethods:        []string{"header"},
	})
}

func (h *Handler) AuthorizationServer(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, authorizationServer{
		Issuer:                h.config.PublicURL,
		AuthorizationEndpoint: h.config.PublicURL + "/oauth/authorize",
		TokenEndpoint:         h.config.PublicURL + "/oauth/token",
		RegistrationEndpoint:  h.config.PublicURL + "/oauth/register",
		Scopes:                h.config.Scopes(),
		ResponseTypes:         responseTypes,
		GrantTypes:            grantTypes,
		CodeChallengeMethods:  []string{"S256"},
		AuthMethods:           []string{publicAuthMethod},
		IssuerInResponse:      true,
		ClientDocuments:       true,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if !h.registerLimiter.Allow(httpserver.ClientNetwork(r)) {
		writeError(w, domain.TooManyRequests())
		return
	}
	var meta domain.ClientMetadata
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRegistrationBytes)).Decode(&meta); err != nil {
		writeError(w, domain.InvalidClientMetadata("body must be a JSON object of at most 16 KB"))
		return
	}
	client, err := h.clients.Register(r.Context(), meta)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusCreated, registeredClient{
		ClientID:      client.ID,
		IssuedAt:      time.Now().Unix(),
		Name:          client.Name,
		RedirectURIs:  client.RedirectURIs,
		GrantTypes:    grantTypes,
		ResponseTypes: responseTypes,
		AuthMethod:    publicAuthMethod,
	})
}

func (h *Handler) Authorize(w http.ResponseWriter, r *http.Request) {
	if !h.authorizeLimiter.Allow(httpserver.ClientNetwork(r)) {
		writeError(w, domain.TooManyRequests())
		return
	}
	query := r.URL.Query()
	location, err := h.authorize.Start(r.Context(), application.AuthorizeParams{
		ResponseType:    query.Get("response_type"),
		ClientID:        query.Get("client_id"),
		RedirectURI:     query.Get("redirect_uri"),
		State:           query.Get("state"),
		Scope:           query.Get("scope"),
		Challenge:       query.Get("code_challenge"),
		ChallengeMethod: query.Get("code_challenge_method"),
		Resources:       query["resource"],
	})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, location, http.StatusFound)
}

func writeError(w http.ResponseWriter, err error) {
	var oauthErr *domain.OAuthError
	if !errors.As(err, &oauthErr) {
		httpserver.WriteError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, oauthErr.Status, errorBody{Error: oauthErr.Code, Description: oauthErr.Description})
}
