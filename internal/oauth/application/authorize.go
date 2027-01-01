package application

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const (
	maxStateBytes      = 1024
	maxPendingRequests = 1000
)

type Authorize struct {
	config  Config
	clients *Clients
	repo    domain.RequestRepository
}

func NewAuthorize(config Config, clients *Clients, repo domain.RequestRepository) *Authorize {
	return &Authorize{config: config, clients: clients, repo: repo}
}

type AuthorizeParams struct {
	ResponseType    string
	ClientID        string
	RedirectURI     string
	State           string
	Scope           string
	Challenge       string
	ChallengeMethod string
	Resources       []string
}

func (a *Authorize) Start(ctx context.Context, p AuthorizeParams) (location string, err error) {
	if !storable(p.ClientID) || !storable(p.State) {
		return "", domain.InvalidRequest("parameters must be valid text")
	}
	if len(p.State) > maxStateBytes {
		return "", domain.InvalidRequest("state must be at most 1024 bytes")
	}
	client, err := a.clients.Resolve(ctx, p.ClientID)
	if err != nil {
		return "", err
	}
	if !client.AcceptsRedirect(p.RedirectURI) {
		return "", domain.InvalidRequest("redirect_uri is not registered for this client")
	}
	request := domain.AuthRequest{
		ClientID: client.ID, RedirectURI: p.RedirectURI, State: p.State,
		Scopes: []string{domain.ReadScope}, CodeChallenge: p.Challenge,
	}
	if code := a.refusal(p); code != "" {
		return request.Callback(a.config.PublicURL, map[string]string{"error": code}), nil
	}
	id, added, err := a.repo.AddRequest(ctx, request, domain.RequestTTL, maxPendingRequests)
	if err != nil {
		return "", err
	}
	if !added {
		return "", domain.TemporarilyUnavailable(http.StatusServiceUnavailable)
	}
	return a.config.AppURL + "/admin/ket-noi?request=" + url.QueryEscape(id), nil
}

func (a *Authorize) refusal(p AuthorizeParams) string {
	switch {
	case p.ResponseType != "code":
		return "unsupported_response_type"
	case !domain.ValidChallenge(p.Challenge, p.ChallengeMethod):
		return "invalid_request"
	case !a.config.AcceptsResources(p.Resources):
		return "invalid_target"
	case p.Scope != "" && !slices.Contains(strings.Fields(p.Scope), domain.ReadScope):
		return "invalid_scope"
	}
	return ""
}

func storable(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}
