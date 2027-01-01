//go:build integration

package presentation_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	authinfra "github.com/u-huey/elc-go/internal/auth/infrastructure"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/mcp/presentation"
	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
	oauthdomain "github.com/u-huey/elc-go/internal/oauth/domain"
	oauthinfra "github.com/u-huey/elc-go/internal/oauth/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const (
	publicURL = "https://mcp.example.com"
	challenge = `Bearer resource_metadata="https://mcp.example.com/.well-known/oauth-protected-resource/mcp"`
	listTools = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
)

var (
	webTokens      = authinfra.NewJWTTokenIssuer("test-secret", time.Hour)
	readOnlyConfig = oauthapplication.Config{PublicURL: publicURL}
	writesConfig   = oauthapplication.Config{PublicURL: publicURL, WritesEnabled: true}
)

type noInput struct{}

type whoami struct {
	Name string `json:"name"`
}

func fakeTools() []presentation.Tool {
	failing := func(name string, run func() error) presentation.Tool {
		return presentation.ReadOnlyTool(name, name, authdomain.CanWriteContent,
			func(context.Context, noInput) (whoami, error) { return whoami{}, run() })
	}
	return []presentation.Tool{
		presentation.ReadOnlyTool("whoami", "Tên người đang gọi", authdomain.CanWriteContent,
			func(ctx context.Context, _ noInput) (whoami, error) {
				return whoami{Name: presentation.IdentityFrom(ctx).Name}, nil
			}),
		presentation.ReadOnlyTool("admin_only", "Chỉ admin", authdomain.CanPublishContent,
			func(context.Context, noInput) (whoami, error) { return whoami{}, nil }),
		failing("slow", func() error { return fmt.Errorf("query: %w", context.DeadlineExceeded) }),
		presentation.ReadOnlyTool("time_left", "Thời gian còn lại", authdomain.CanWriteContent,
			func(ctx context.Context, _ noInput) (whoami, error) {
				deadline, limited := ctx.Deadline()
				if !limited || time.Until(deadline) > 15*time.Second {
					return whoami{}, errors.New("no deadline")
				}
				return whoami{}, nil
			}),
		failing("missing", func() error { return apperr.NewNotFoundError("news") }),
		failing("broken", func() error { return errors.New("secret database detail") }),
		failing("panics", func() error { panic("secret panic detail") }),
	}
}

type gateway struct {
	pool   *pgxpool.Pool
	repo   *oauthinfra.Repository
	server *httptest.Server
}

type staff struct {
	userID, grantID, token string
}

func startGateway(t *testing.T) gateway {
	t.Helper()
	return startGatewayWith(t, readOnlyConfig, fakeTools())
}

func startGatewayWith(t *testing.T, config oauthapplication.Config, tools []presentation.Tool) gateway {
	t.Helper()
	pool, err := db.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	repo := oauthinfra.NewRepository(pool)
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/mcp",
		presentation.NewHandler(oauthapplication.NewService(repo), config, tools, zap.NewNop()))
	changespresentation.RegisterRoutes(router, changespresentation.NewHandler(nil), webTokens)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	return gateway{pool: pool, repo: repo, server: server}
}

func (g gateway) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := g.pool.Exec(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (g gateway) connect(t *testing.T, role string) staff {
	t.Helper()
	ctx := context.Background()
	email := fmt.Sprintf("mcp-%d@example.com", time.Now().UnixNano())
	var s staff
	if err := g.pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, name, role)
		VALUES ($1, 'hash', 'Nhân viên', $2) RETURNING id`, email, role).Scan(&s.userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	g.exec(t, `INSERT INTO mcp_clients (client_id, source, name, redirect_uris)
		VALUES ($1, 'dcr', 'Test', ARRAY['http://localhost/callback'])`, email)
	t.Cleanup(func() {
		g.exec(t, "DELETE FROM mcp_audit WHERE user_id = $1", s.userID)
		g.exec(t, "DELETE FROM users WHERE id = $1", s.userID)
		g.exec(t, "DELETE FROM mcp_clients WHERE client_id = $1", email)
	})
	var err error
	s.grantID, err = g.repo.CreateGrant(ctx, oauthdomain.Grant{
		ClientID: email, UserID: s.userID, RedirectHost: "localhost", Scopes: []string{"elc.read"},
	})
	if err != nil {
		t.Fatalf("create grant: %v", err)
	}
	s.token = g.addToken(t, s.grantID, oauthdomain.AccessToken, time.Hour)
	return s
}

func (g gateway) addToken(t *testing.T, grantID string, kind oauthdomain.TokenKind, ttl time.Duration) string {
	t.Helper()
	raw, hash, err := authdomain.GenerateSecureToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.repo.AddToken(context.Background(), oauthdomain.Token{GrantID: grantID, Kind: kind, Hash: hash, TTL: ttl}); err != nil {
		t.Fatalf("add token: %v", err)
	}
	return raw
}

func (g gateway) post(t *testing.T, path, token, origin, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, g.server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "mcp.example.com"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

type withToken string

func (token withToken) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+string(token))
	return http.DefaultTransport.RoundTrip(req)
}

func (g gateway) openClient(t *testing.T, s staff) *sdk.ClientSession {
	t.Helper()
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint: g.server.URL + "/mcp", HTTPClient: &http.Client{Transport: withToken(s.token)},
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func (g gateway) audited(t *testing.T, s staff, action, outcome string) int {
	t.Helper()
	var n int
	if err := g.pool.QueryRow(context.Background(),
		"SELECT count(*) FROM mcp_audit WHERE user_id = $1 AND grant_id = $2 AND action = $3 AND outcome = $4",
		s.userID, s.grantID, action, outcome).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func textOf(result *sdk.CallToolResult) string {
	var text strings.Builder
	for _, content := range result.Content {
		if part, ok := content.(*sdk.TextContent); ok {
			text.WriteString(part.Text)
		}
	}
	return text.String()
}

func TestMCPRejectsToken(t *testing.T) {
	g := startGateway(t)
	cases := map[string]func(t *testing.T, s staff) string{
		"missing": func(*testing.T, staff) string { return "" },
		"unknown": func(*testing.T, staff) string { return "unknown" },
		"expired": func(t *testing.T, s staff) string {
			return g.addToken(t, s.grantID, oauthdomain.AccessToken, -time.Second)
		},
		"refresh": func(t *testing.T, s staff) string {
			return g.addToken(t, s.grantID, oauthdomain.RefreshToken, time.Hour)
		},
		"web JWT": func(t *testing.T, s staff) string {
			jwt, err := webTokens.IssueAccessToken(s.userID, authdomain.RoleUser)
			if err != nil {
				t.Fatal(err)
			}
			return jwt
		},
		"revoked": func(t *testing.T, s staff) string {
			if err := g.repo.RevokeGrant(context.Background(), s.grantID, oauthdomain.Disconnected); err != nil {
				t.Fatal(err)
			}
			return s.token
		},
		"disabled account": func(t *testing.T, s staff) string {
			g.exec(t, "UPDATE users SET status = 'disabled' WHERE id = $1", s.userID)
			return s.token
		},
		"demoted to member": func(t *testing.T, s staff) string {
			g.exec(t, "UPDATE users SET role = 'member' WHERE id = $1", s.userID)
			return s.token
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			s := g.connect(t, "user")
			if res := g.post(t, "/mcp", s.token, "", listTools); res.StatusCode != http.StatusOK {
				t.Fatalf("valid token: want 200, got %d", res.StatusCode)
			}
			res := g.post(t, "/mcp", prepare(t, s), "", listTools)
			if res.StatusCode != http.StatusUnauthorized || res.Header.Get("WWW-Authenticate") != challenge {
				t.Fatalf("want 401 with challenge, got %d %q", res.StatusCode, res.Header.Get("WWW-Authenticate"))
			}
		})
	}
}

func TestRESTRejectsMCPToken(t *testing.T) {
	g := startGateway(t)
	s := g.connect(t, "super_admin")
	memberJWT, err := webTokens.IssueAccessToken(s.userID, authdomain.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	approve := "/changes/00000000-0000-0000-0000-000000000000/approve"
	if res := g.post(t, approve, memberJWT, "", "{}"); res.StatusCode != http.StatusForbidden {
		t.Fatalf("web JWT of a member: want 403, got %d", res.StatusCode)
	}
	if res := g.post(t, approve, s.token, "", "{}"); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("MCP token: want 401, got %d", res.StatusCode)
	}
}

func TestMCPChecksOriginAndBodySize(t *testing.T) {
	g := startGateway(t)
	s := g.connect(t, "user")
	for origin, want := range map[string]int{
		"":                         200,
		publicURL:                  200,
		"https://claude.ai":        200,
		"https://evil.example.com": 403,
		"null":                     403,
	} {
		if res := g.post(t, "/mcp", s.token, origin, listTools); res.StatusCode != want {
			t.Errorf("origin %q: want %d, got %d", origin, want, res.StatusCode)
		}
	}
	if res := g.post(t, "/mcp", s.token, "", strings.Repeat(" ", 256<<10)+listTools); res.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("large body: want 413, got %d", res.StatusCode)
	}
}

func TestMCPRejectsBatch(t *testing.T) {
	g := startGateway(t)
	s := g.connect(t, "user")
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`
	for _, body := range []string{"[" + call + "]", " \r\n\t[" + call + "]"} {
		if res := g.post(t, "/mcp", s.token, "", body); res.StatusCode != http.StatusBadRequest {
			t.Errorf("want 400, got %d", res.StatusCode)
		}
	}
	if n := g.audited(t, s, "whoami", "ok"); n != 0 {
		t.Errorf("batch ran %d calls", n)
	}
}

func TestSDKClientSeesToolsOfItsRole(t *testing.T) {
	g := startGateway(t)
	ctx := context.Background()
	for role, want := range map[string]int{"user": 6, "admin": 7} {
		session := g.openClient(t, g.connect(t, role))
		listed, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("%s: list tools: %v", role, err)
		}
		if len(listed.Tools) != want {
			t.Errorf("%s: want %d tools, got %d", role, want, len(listed.Tools))
		}
		for _, tool := range listed.Tools {
			if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
				t.Errorf("%s: %s has no readOnlyHint", role, tool.Name)
			}
		}
		text := session.InitializeResult().Instructions
		if !strings.Contains(text, "untrusted_*") || utf8.RuneCountInString(text) > 512 {
			t.Errorf("instructions = %q", text)
		}
	}
}

func TestToolCallsAreAudited(t *testing.T) {
	g := startGateway(t)
	s := g.connect(t, "user")
	session := g.openClient(t, s)
	cases := []struct {
		tool, action, outcome string
		args                  map[string]any
	}{
		{tool: "whoami", action: "whoami", outcome: "ok"},
		{tool: "whoami", action: "whoami", outcome: "invalid_request", args: map[string]any{"extra": 1}},
		{tool: "time_left", action: "time_left", outcome: "ok"},
		{tool: "slow", action: "slow", outcome: "timeout"},
		{tool: "missing", action: "missing", outcome: "not_found"},
		{tool: "broken", action: "broken", outcome: "internal"},
		{tool: "panics", action: "panics", outcome: "internal"},
		{tool: "admin_only", action: "admin_only", outcome: "invalid_request"},
		{tool: "0900000001", action: "unknown", outcome: "invalid_request"},
	}
	for _, c := range cases {
		result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: c.tool, Arguments: c.args})
		failed := err != nil || result.IsError
		if failed != (c.outcome != "ok") {
			t.Errorf("%s: err = %v, result = %+v", c.tool, err, result)
		}
		if c.tool == "whoami" && c.outcome == "ok" && !strings.Contains(textOf(result), "Nhân viên") {
			t.Errorf("identity did not reach the tool: %s", textOf(result))
		}
		if strings.Contains(fmt.Sprint(err), "secret") || (result != nil && strings.Contains(textOf(result), "secret")) {
			t.Errorf("%s leaks internal detail", c.tool)
		}
		if n := g.audited(t, s, c.action, c.outcome); n != 1 {
			t.Errorf("%s: want 1 audit row %s/%s, got %d", c.tool, c.action, c.outcome, n)
		}
	}
}

func TestSixtyCallsPerMinutePerPerson(t *testing.T) {
	g := startGateway(t)
	busy, other := g.connect(t, "user"), g.connect(t, "user")
	call := func(session *sdk.ClientSession) *sdk.CallToolResult {
		t.Helper()
		result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "whoami"})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	session := g.openClient(t, busy)
	for i := range 60 {
		if result := call(session); result.IsError {
			t.Fatalf("call %d refused: %s", i+1, textOf(result))
		}
	}
	for i := range 3 {
		if !call(session).IsError {
			t.Errorf("call %d must be refused", 61+i)
		}
	}
	if call(g.openClient(t, other)).IsError {
		t.Error("another person must not be limited")
	}
	if ok, refused := g.audited(t, busy, "whoami", "ok"), g.audited(t, busy, "whoami", "too_many_requests"); ok != 60 || refused != 1 {
		t.Errorf("audit: ok = %d, refused = %d", ok, refused)
	}
}
