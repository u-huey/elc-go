package presentation

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
)

type savedClients struct {
	domain.ClientRepository
	full  bool
	saved []domain.Client
}

func (s *savedClients) AddRegisteredClient(_ context.Context, client domain.Client, _ int) (bool, error) {
	if s.full {
		return false, nil
	}
	s.saved = append(s.saved, client)
	return true, nil
}

func newServer(repo *savedClients) http.Handler {
	r := chi.NewRouter()
	RegisterRoutes(r, NewHandler(application.Config{PublicURL: "https://mcp.example.com"}, application.NewClients(repo, nil), nil, nil))
	return r
}

func register(server http.Handler, body string) *httptest.ResponseRecorder {
	return registerFrom(server, body, "203.0.113.5")
}

func registerFrom(server http.Handler, body, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/oauth/register", strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("X-Forwarded-For", ip)
	w := httptest.NewRecorder()
	server.ServeHTTP(w, r)
	return w
}

const claudeCode = `{"client_name":"Claude Code","redirect_uris":["http://localhost:3118/callback"],"token_endpoint_auth_method":"none"}`

func TestRegisterSavesPublicClient(t *testing.T) {
	repo := &savedClients{}
	w := register(newServer(repo), claudeCode)
	if w.Code != http.StatusCreated || len(repo.saved) != 1 || repo.saved[0].ID == "" ||
		!strings.Contains(w.Body.String(), `"client_id":"`+repo.saved[0].ID+`"`) ||
		!strings.Contains(w.Body.String(), `"token_endpoint_auth_method":"none"`) {
		t.Fatalf("status %d, body %s, saved %+v", w.Code, w.Body, repo.saved)
	}
}

func TestRegisterRejects(t *testing.T) {
	cases := map[string]struct {
		body   string
		full   bool
		status int
		code   string
	}{
		"foreign redirect": {`{"redirect_uris":["https://evil.com/cb"]}`, false, 400, "invalid_redirect_uri"},
		"not json":         {`client`, false, 400, "invalid_client_metadata"},
		"too large":        {`{"client_name":"` + strings.Repeat("a", maxRegistrationBytes) + `"}`, false, 400, "invalid_client_metadata"},
		"too many unused":  {claudeCode, true, 503, "temporarily_unavailable"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &savedClients{full: c.full}
			w := register(newServer(repo), c.body)
			if w.Code != c.status || !strings.Contains(w.Body.String(), `"error":"`+c.code+`"`) || len(repo.saved) != 0 {
				t.Fatalf("status %d, body %s, saved %d", w.Code, w.Body, len(repo.saved))
			}
		})
	}
}

func TestRegisterLimitedPerNetwork(t *testing.T) {
	server := newServer(&savedClients{})
	for i := range registrationsPerHour {
		if w := registerFrom(server, claudeCode, fmt.Sprintf("2001:db8:1:2::%x", i+1)); w.Code != http.StatusCreated {
			t.Fatalf("status %d before the limit", w.Code)
		}
	}
	if w := registerFrom(server, claudeCode, "2001:db8:1:2:ffff::1"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", w.Code)
	}
}
