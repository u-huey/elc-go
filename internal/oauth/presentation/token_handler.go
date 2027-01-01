package presentation

import (
	"net/http"
	"strings"

	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

const maxTokenRequestBytes = 16 << 10

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

func (h *Handler) Token(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTokenRequestBytes)
	if err := r.ParseForm(); err != nil {
		writeError(w, domain.InvalidRequest("body must be a form of at most 16 KB"))
		return
	}
	pair, err := h.issueTokens(r)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJSON(w, http.StatusOK, tokenResponse{
		AccessToken:  pair.Access,
		TokenType:    "Bearer",
		ExpiresIn:    int(domain.AccessTokenTTL.Seconds()),
		RefreshToken: pair.Refresh,
		Scope:        strings.Join(pair.Scopes, " "),
	})
}

func (h *Handler) issueTokens(r *http.Request) (domain.TokenPair, error) {
	form := r.PostForm
	if !h.config.AcceptsResources(form["resource"]) {
		return domain.TokenPair{}, domain.InvalidTarget()
	}
	switch form.Get("grant_type") {
	case "authorization_code":
		return h.tokens.ExchangeCode(r.Context(), form.Get("code"), form.Get("client_id"), form.Get("redirect_uri"), form.Get("code_verifier"))
	case "refresh_token":
		return h.tokens.Refresh(r.Context(), form.Get("refresh_token"), form.Get("client_id"))
	}
	return domain.TokenPair{}, domain.UnsupportedGrantType()
}
