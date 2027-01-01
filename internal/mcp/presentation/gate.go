package presentation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
	oauthdomain "github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type identityKey struct{}

func IdentityFrom(ctx context.Context) oauthdomain.Identity {
	identity, _ := ctx.Value(identityKey{}).(oauthdomain.Identity)
	return identity
}

func checkOrigin(publicURL string, next http.Handler) http.Handler {
	allowed := []string{"", publicURL, "https://claude.ai", "https://claude.com", "https://chatgpt.com"}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(allowed, r.Header.Get("Origin")) {
			httpserver.WriteError(w, apperr.NewForbiddenError("origin not allowed"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requireToken(access *oauthapplication.Service, publicURL string, next http.Handler) http.Handler {
	challenge := `Bearer resource_metadata="` + publicURL + `/.well-known/oauth-protected-resource/mcp"`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, err := authenticate(access, r)
		if err != nil {
			var appErr *apperr.AppError
			if errors.As(err, &appErr) && appErr.Status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", challenge)
			}
			httpserver.WriteError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, identity)))
	})
}

func rejectBatch(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		case err != nil:
			httpserver.WriteError(w, apperr.NewValidationError("cannot read request body", nil))
		case bytes.HasPrefix(bytes.TrimLeft(body, " \t\r\n"), []byte("[")):
			httpserver.WriteError(w, apperr.NewValidationError("batch requests are not supported", nil))
		default:
			r.Body = io.NopCloser(bytes.NewReader(body))
			next.ServeHTTP(w, r)
		}
	})
}

func authenticate(access *oauthapplication.Service, r *http.Request) (oauthdomain.Identity, error) {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") || token == "" {
		return oauthdomain.Identity{}, apperr.NewUnauthorizedError("missing bearer token")
	}
	return access.Authenticate(r.Context(), token)
}
