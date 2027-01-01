//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"errors"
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
	"github.com/u-huey/elc-go/internal/platform/httpserver"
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
	userID string
}

type userIDAsToken struct{}

func (userIDAsToken) Verify(token string) (httpserver.Claims, error) {
	if token == "invalid" {
		return httpserver.Claims{}, errors.New("invalid")
	}
	return httpserver.Claims{UserID: token, Role: "admin"}, nil
}

func newFlow(t *testing.T) *flow {
	t.Helper()
	return newFlowWith(t, false)
}

func newFlowWith(t *testing.T, writes bool) *flow {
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
	if err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash, name, role)
		VALUES ('mcp-flow@example.com', 'hash', 'Nhân viên', 'user') RETURNING id`).Scan(&f.userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	f.exec(`INSERT INTO mcp_clients (client_id, source, name, redirect_uris) VALUES
		('client-1', 'dcr', 'Claude Code', ARRAY['http://localhost/callback']),
		('client-2', 'dcr', 'App khác', ARRAY['http://localhost/callback'])`)

	f.serve(writes)
	return f
}

func (f *flow) serve(writes bool) {
	config := application.Config{PublicURL: issuer, AppURL: "https://example.com", WritesEnabled: writes}
	repo := infrastructure.NewRepository(f.tx)
	clients := application.NewClients(repo, infrastructure.NewDocumentFetcher())
	authorize := application.NewAuthorize(config, clients, repo)
	consent := application.NewConsent(config, repo)
	router := chi.NewRouter()
	RegisterRoutes(router, NewHandler(config, clients, authorize, application.NewTokens(repo)))
	RegisterConsentRoutes(router, NewConsentHandler(consent), userIDAsToken{})
	RegisterConnectionRoutes(router, NewConnectionHandler(application.NewConnections(repo)), userIDAsToken{})
	f.server = router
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
	return f.requestIDFor("elc.read")
}

func (f *flow) requestIDFor(scope string) string {
	f.t.Helper()
	w := f.authorize(map[string]string{"scope": scope})
	id, ok := strings.CutPrefix(w.Header().Get("Location"), "https://example.com/admin/ket-noi?request=")
	if w.Code != http.StatusFound || !ok {
		f.t.Fatalf("authorize: status %d, location %q, body %s", w.Code, w.Header().Get("Location"), w.Body)
	}
	return id
}

func (f *flow) admin(method, path, token string) (status int, body map[string]any) {
	f.t.Helper()
	return f.adminWith(method, path, token, "")
}

func (f *flow) adminWith(method, path, token, sent string) (status int, body map[string]any) {
	f.t.Helper()
	r := httptest.NewRequest(method, "/admin/mcp/requests/"+path, strings.NewReader(sent))
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	f.server.ServeHTTP(w, r)
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		f.t.Fatalf("%s %s: status %d, body %q", method, path, w.Code, w.Body)
	}
	if w.Code == http.StatusOK && w.Header().Get("Cache-Control") != "no-store" {
		f.t.Errorf("%s %s may be cached", method, path)
	}
	return w.Code, body
}

func (f *flow) callbackParams(body map[string]any) url.Values {
	f.t.Helper()
	raw, _ := body["redirect_url"].(string)
	u, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(raw, callback+"?") {
		f.t.Fatalf("redirect_url = %q", raw)
	}
	return u.Query()
}

func TestStaffApprovesOnce(t *testing.T) {
	f := newFlow(t)
	id := f.requestID()

	status, shown := f.admin(http.MethodGet, id, f.userID)
	if status != 200 || shown["client_name"] != "Claude Code" || shown["redirect_host"] != "localhost:3118" ||
		shown["expires_at"] == nil || len(shown["scopes"].([]any)) != 1 {
		t.Fatalf("show: %d %v", status, shown)
	}
	status, body := f.admin(http.MethodPost, id+"/approve", f.userID)
	params := f.callbackParams(body)
	if status != 200 || params.Get("code") == "" || params.Get("state") != "s t&1" || params.Get("iss") != issuer {
		t.Fatalf("approve: %d %v", status, body)
	}
	for _, again := range []string{"/approve", "/deny"} {
		if status, body := f.admin(http.MethodPost, id+again, f.userID); status != 404 || body["code"] != "NOT_FOUND" {
			t.Fatalf("second answer %s: %d %v", again, status, body)
		}
	}
}

func TestStaffDenies(t *testing.T) {
	f := newFlow(t)
	status, body := f.admin(http.MethodPost, f.requestID()+"/deny", f.userID)
	params := f.callbackParams(body)
	if status != 200 || params.Get("error") != "access_denied" || params.Has("code") || params.Get("iss") != issuer {
		t.Fatalf("deny: %d %v", status, body)
	}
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

func TestAnsweringRefused(t *testing.T) {
	for name, c := range map[string]struct {
		prepare string
		status  int
		code    string
	}{
		"member":   {"UPDATE users SET role = 'member' WHERE id = $1", 403, "FORBIDDEN"},
		"disabled": {"UPDATE users SET status = 'disabled' WHERE id = $1", 403, "FORBIDDEN"},
		"expired":  {"UPDATE mcp_auth_requests SET expires_at = now() WHERE $1::uuid IS NOT NULL", 404, "NOT_FOUND"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			id := f.requestID()
			f.exec(c.prepare, f.userID)
			for _, call := range [][2]string{{"GET", ""}, {"POST", "/approve"}, {"POST", "/deny"}} {
				if status, body := f.admin(call[0], id+call[1], f.userID); status != c.status || body["code"] != c.code {
					t.Errorf("%s %s: %d %v", call[0], call[1], status, body)
				}
			}
		})
	}
	f := newFlow(t)
	if status, body := f.admin("GET", "r1", f.userID); status != 404 || body["code"] != "NOT_FOUND" {
		t.Errorf("malformed id: %d %v", status, body)
	}
	if status, _ := f.admin("POST", f.requestID()+"/approve", "invalid"); status != 401 {
		t.Errorf("no login: %d", status)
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
	for range authorizesPerWindow {
		f.requestID()
	}
	if w := f.authorize(nil); w.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", w.Code)
	}
}

func (f *flow) count(query string, args ...any) (n int) {
	f.t.Helper()
	if err := f.tx.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		f.t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestAuthorizeDropsOldestWaitingRequestWhenFull(t *testing.T) {
	f := newFlow(t)
	f.exec("DELETE FROM mcp_auth_requests")
	code := f.approvedCode()
	f.exec("UPDATE mcp_auth_requests SET created_at = now() - interval '1 hour'")
	f.exec(`INSERT INTO mcp_auth_requests (client_id, redirect_uri, state, scopes, code_challenge, created_at, expires_at)
		SELECT 'client-1', $1, n, ARRAY['elc.read'], $2, now() - n * interval '1 second', now() + interval '5 minutes'
		FROM generate_series(1, 1000) n`, callback, challenge)

	id := f.requestID()

	if status, _ := f.admin(http.MethodGet, id, f.userID); status != http.StatusOK {
		t.Errorf("new request: status %d", status)
	}
	if n := f.count("SELECT count(*) FROM mcp_auth_requests WHERE decided_at IS NULL"); n != 1000 {
		t.Errorf("%d requests wait, want 1000", n)
	}
	if f.count("SELECT count(*) FROM mcp_auth_requests WHERE state = '1000'") != 0 ||
		f.count("SELECT count(*) FROM mcp_auth_requests WHERE state = '999'") != 1 {
		t.Error("only the oldest waiting request must be dropped")
	}
	if answer := f.exchange(code, nil); answer.status != http.StatusOK {
		t.Errorf("approved code lost: %+v", answer)
	}
}

func TestRegisterDropsOldestIdleClientWhenFull(t *testing.T) {
	f := newFlow(t)
	f.exec("UPDATE mcp_clients SET last_used_at = now()")
	f.exec(`INSERT INTO mcp_clients (client_id, source, name, redirect_uris, created_at)
		SELECT 'idle-' || n, 'dcr', 'App', ARRAY['http://localhost/callback'], now() - n * interval '1 second'
		FROM generate_series(1, 1000) n`)
	f.exec(`INSERT INTO mcp_clients (client_id, source, name, redirect_uris, created_at, last_used_at)
		SELECT id, 'dcr', 'App', ARRAY['http://localhost/callback'], now() - interval '1 hour',
			CASE WHEN id = 'kept-used' THEN now() END
		FROM unnest(ARRAY['kept-used', 'kept-waiting', 'kept-code', 'kept-grant']) id`)
	f.exec(`INSERT INTO mcp_auth_requests (client_id, redirect_uri, scopes, code_challenge, expires_at)
		VALUES ('kept-waiting', $1, ARRAY['elc.read'], $2, now() + interval '5 minutes')`, callback, challenge)
	f.exec(`INSERT INTO mcp_auth_requests (client_id, redirect_uri, scopes, code_challenge, expires_at,
			user_id, decided_at, code_hash, code_expires_at)
		VALUES ('kept-code', $1, ARRAY['elc.read'], $2, now() - interval '1 second',
			$3, now(), repeat('a', 64), now() + interval '30 seconds')`, callback, challenge, f.userID)
	f.exec(`INSERT INTO mcp_grants (client_id, user_id, redirect_host, scopes)
		VALUES ('kept-grant', $1, 'localhost', ARRAY['elc.read'])`, f.userID)

	if w := register(f.server, claudeCode); w.Code != http.StatusCreated {
		t.Fatalf("status %d, body %s", w.Code, w.Body)
	}

	if f.count("SELECT count(*) FROM mcp_clients WHERE client_id = 'idle-1000'") != 0 ||
		f.count("SELECT count(*) FROM mcp_clients WHERE client_id LIKE 'idle-%'") != 999 {
		t.Error("only the oldest idle client must be dropped")
	}
	if n := f.count("SELECT count(*) FROM mcp_clients WHERE client_id LIKE 'kept-%'"); n != 4 {
		t.Errorf("%d clients in use are left, want 4", n)
	}
}
