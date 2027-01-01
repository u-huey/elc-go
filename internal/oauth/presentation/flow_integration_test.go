//go:build integration

package presentation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const (
	issuer    = "https://mcp.example.com"
	callback  = "http://localhost:3118/callback"
	challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

type flow struct {
	t      *testing.T
	tx     pgx.Tx
	server http.Handler
}

func newFlow(t *testing.T) *flow {
	t.Helper()
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	f := &flow{t: t, tx: tx}
	f.exec(`INSERT INTO mcp_clients (client_id, source, name, redirect_uris) VALUES
		('client-1', 'dcr', 'Claude Code', ARRAY['http://localhost/callback']),
		('client-2', 'dcr', 'App khác', ARRAY['http://localhost/callback'])`)

	config := application.Config{PublicURL: issuer, AppURL: "https://example.com"}
	repo := infrastructure.NewRepository(tx)
	clients := application.NewClients(repo, infrastructure.NewDocumentFetcher())
	authorize := application.NewAuthorize(config, clients, repo)
	router := chi.NewRouter()
	RegisterRoutes(router, NewHandler(config, clients, authorize))
	f.server = router
	return f
}

func (f *flow) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.tx.Exec(context.Background(), query, args...); err != nil {
		f.t.Fatalf("%s: %v", query, err)
	}
}

func (f *flow) authorize(change map[string]string) *httptest.ResponseRecorder {
	query := url.Values{
		"response_type": {"code"}, "client_id": {"client-1"}, "redirect_uri": {callback}, "state": {"s t&1"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {issuer + "/mcp"}, "scope": {"elc.read"},
	}
	for key, value := range change {
		query.Del(key)
		if value != "" {
			query.Set(key, value)
		}
	}
	w := httptest.NewRecorder()
	f.server.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+query.Encode(), nil))
	return w
}

func (f *flow) requestID() string {
	f.t.Helper()
	w := f.authorize(nil)
	id, ok := strings.CutPrefix(w.Header().Get("Location"), "https://example.com/admin/ket-noi?request=")
	if w.Code != http.StatusFound || !ok {
		f.t.Fatalf("authorize: status %d, location %q, body %s", w.Code, w.Header().Get("Location"), w.Body)
	}
	return id
}

func TestAuthorizeNeverRedirectsToUnknownAddress(t *testing.T) {
	f := newFlow(t)
	for name, change := range map[string]map[string]string{
		"foreign redirect": {"redirect_uri": "https://evil.com/cb"},
		"other path":       {"redirect_uri": "http://localhost:3118/other"},
		"other loopback":   {"redirect_uri": "http://127.0.0.1:3118/callback"},
		"not registered":   {"redirect_uri": "https://claude.ai/api/mcp/auth_callback"},
		"no redirect":      {"redirect_uri": ""},
		"unknown client":   {"client_id": "unknown"},
		"foreign document": {"client_id": "https://evil.com/client"},
		"text with a NUL":  {"client_id": "a\x00"},
		"state too long":   {"state": strings.Repeat("ạ", 342)},
	} {
		if w := f.authorize(change); w.Code != 400 || w.Header().Get("Location") != "" {
			t.Errorf("%s: status %d, location %q", name, w.Code, w.Header().Get("Location"))
		}
	}
}

func TestAuthorizeReturnsErrorsToClient(t *testing.T) {
	f := newFlow(t)
	for name, c := range map[string]struct{ key, value, code string }{
		"no pkce":        {"code_challenge", "", "invalid_request"},
		"plain pkce":     {"code_challenge_method", "plain", "invalid_request"},
		"no pkce method": {"code_challenge_method", "", "invalid_request"},
		"other resource": {"resource", "https://evil.com/mcp", "invalid_target"},
		"other scope":    {"scope", "elc.write", "invalid_scope"},
		"implicit flow":  {"response_type", "token", "unsupported_response_type"},
	} {
		w := f.authorize(map[string]string{c.key: c.value})
		location, _ := url.Parse(w.Header().Get("Location"))
		if w.Code != 302 || location.Host != "localhost:3118" || location.Query().Get("error") != c.code ||
			location.Query().Get("iss") != issuer || location.Query().Get("state") != "s t&1" {
			t.Errorf("%s: status %d, location %s", name, w.Code, location)
		}
	}
}

func TestAuthorizeSavesRequestAndOpensConsentPage(t *testing.T) {
	f := newFlow(t)
	id := f.requestID()
	var live bool
	err := f.tx.QueryRow(context.Background(), `SELECT redirect_uri = $2 AND code_challenge = $3 AND decided_at IS NULL
		AND expires_at > now() + interval '9 minutes' FROM mcp_auth_requests WHERE id = $1`, id, callback, challenge).Scan(&live)
	if err != nil || !live {
		t.Fatalf("saved = %v, err = %v", live, err)
	}
}

func TestAuthorizeLimitedPerNetwork(t *testing.T) {
	f := newFlow(t)
	for range authorizesPerMinute {
		f.requestID()
	}
	if w := f.authorize(nil); w.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", w.Code)
	}
}

func TestAuthorizeStopsWhenTooManyRequestsWait(t *testing.T) {
	f := newFlow(t)
	f.exec(`INSERT INTO mcp_auth_requests (client_id, redirect_uri, scopes, code_challenge, expires_at)
		SELECT 'client-1', $1, ARRAY['elc.read'], $2, now() + interval '5 minutes' FROM generate_series(1, 1000)`, callback, challenge)
	if w := f.authorize(nil); w.Code != http.StatusServiceUnavailable || w.Header().Get("Location") != "" {
		t.Fatalf("status %d, want 503", w.Code)
	}
	f.exec("UPDATE mcp_auth_requests SET expires_at = now() WHERE id = (SELECT id FROM mcp_auth_requests WHERE expires_at > now() LIMIT 1)")
	f.requestID()
}
