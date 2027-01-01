//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/infrastructure"
)

const codeVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

type tokenAnswer struct {
	status  int
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Scope   string `json:"scope"`
	Expires int    `json:"expires_in"`
	Error   string `json:"error"`
}

func (f *flow) approvedCode() string {
	f.t.Helper()
	status, body := f.admin(http.MethodPost, f.requestID()+"/approve", f.userID)
	if status != 200 {
		f.t.Fatalf("approve: %d %v", status, body)
	}
	return f.callbackParams(body).Get("code")
}

func (f *flow) token(form url.Values, change map[string]string) tokenAnswer {
	f.t.Helper()
	for key, value := range change {
		form.Set(key, value)
	}
	r := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	f.server.ServeHTTP(w, r)
	answer := tokenAnswer{status: w.Code}
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil || w.Header().Get("Cache-Control") != "no-store" {
		f.t.Fatalf("token: status %d, body %q, headers %v", w.Code, w.Body, w.Header())
	}
	return answer
}

func (f *flow) exchange(code string, change map[string]string) tokenAnswer {
	return f.token(url.Values{
		"grant_type": {"authorization_code"}, "code": {code}, "client_id": {"client-1"},
		"redirect_uri": {callback}, "code_verifier": {codeVerifier},
	}, change)
}

func (f *flow) refresh(token string, change map[string]string) tokenAnswer {
	return f.token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token}, "client_id": {"client-1"}}, change)
}

func (f *flow) works(access string) bool {
	identity, err := application.NewService(infrastructure.NewRepository(f.tx)).Authenticate(context.Background(), access)
	return err == nil && identity.UserID == f.userID
}

func (f *flow) revokeReason() (reason string) {
	f.t.Helper()
	if err := f.tx.QueryRow(context.Background(), "SELECT COALESCE(max(revoke_reason), '') FROM mcp_grants").Scan(&reason); err != nil {
		f.t.Fatal(err)
	}
	return reason
}

func TestConnectThenRefresh(t *testing.T) {
	f := newFlow(t)
	first := f.exchange(f.approvedCode(), map[string]string{"resource": issuer + "/mcp"})
	if first.status != 200 || first.Scope != "elc.read" || first.Expires != 3600 || !f.works(first.Access) || f.works(first.Refresh) {
		t.Fatalf("exchange: %+v", first)
	}
	second := f.refresh(first.Refresh, nil)
	if second.status != 200 || second.Refresh == first.Refresh || !f.works(second.Access) {
		t.Fatalf("refresh: %+v", second)
	}
}

func TestReuseRevokesWholeConnection(t *testing.T) {
	t.Run("code", func(t *testing.T) {
		f := newFlow(t)
		code := f.approvedCode()
		first := f.exchange(code, nil)
		if again := f.exchange(code, nil); again.Error != "invalid_grant" {
			t.Fatalf("reused code: %+v", again)
		}
		if f.works(first.Access) || f.refresh(first.Refresh, nil).status == 200 || f.revokeReason() != "code_reused" {
			t.Fatal("connection survived")
		}
	})
	t.Run("refresh token", func(t *testing.T) {
		f := newFlow(t)
		first := f.exchange(f.approvedCode(), nil)
		second := f.refresh(first.Refresh, nil)
		if again := f.refresh(first.Refresh, nil); again.Error != "invalid_grant" {
			t.Fatalf("reused refresh token: %+v", again)
		}
		if f.works(second.Access) || f.refresh(second.Refresh, nil).status == 200 || f.revokeReason() != "refresh_reused" {
			t.Fatal("connection survived")
		}
	})
}

func TestExchangeRejects(t *testing.T) {
	for name, c := range map[string]struct {
		change  map[string]string
		prepare string
		code    string
	}{
		"wrong verifier":        {change: map[string]string{"code_verifier": strings.Repeat("a", 43)}, code: "invalid_grant"},
		"no verifier":           {change: map[string]string{"code_verifier": ""}, code: "invalid_grant"},
		"challenge as verifier": {change: map[string]string{"code_verifier": challenge}, code: "invalid_grant"},
		"other client":          {change: map[string]string{"client_id": "client-2"}, code: "invalid_grant"},
		"other redirect":        {change: map[string]string{"redirect_uri": "http://localhost:9/callback"}, code: "invalid_grant"},
		"unknown code":          {change: map[string]string{"code": "unknown"}, code: "invalid_grant"},
		"other resource":        {change: map[string]string{"resource": "https://evil.com/mcp"}, code: "invalid_target"},
		"other grant type":      {change: map[string]string{"grant_type": "password"}, code: "unsupported_grant_type"},
		"expired code":          {prepare: "UPDATE mcp_auth_requests SET code_expires_at = now() WHERE user_id = $1", code: "invalid_grant"},
		"demoted to member":     {prepare: "UPDATE users SET role = 'member' WHERE id = $1", code: "invalid_grant"},
		"disabled account":      {prepare: "UPDATE users SET status = 'disabled' WHERE id = $1", code: "invalid_grant"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			code := f.approvedCode()
			if c.prepare != "" {
				f.exec(c.prepare, f.userID)
			}
			if got := f.exchange(code, c.change); got.status != 400 || got.Error != c.code || got.Access != "" {
				t.Fatalf("got %+v, want %s", got, c.code)
			}
		})
	}
}

func TestRefreshRejects(t *testing.T) {
	for name, c := range map[string]struct {
		change  map[string]string
		prepare string
		code    string
	}{
		"other client":     {change: map[string]string{"client_id": "client-2"}, code: "invalid_grant"},
		"other resource":   {change: map[string]string{"resource": "https://evil.com/mcp"}, code: "invalid_target"},
		"expired":          {prepare: "UPDATE mcp_tokens SET expires_at = now() WHERE $1::uuid IS NOT NULL", code: "invalid_grant"},
		"disabled account": {prepare: "UPDATE users SET status = 'disabled' WHERE id = $1", code: "invalid_grant"},
		"member":           {prepare: "UPDATE users SET role = 'member' WHERE id = $1", code: "invalid_grant"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			issued := f.exchange(f.approvedCode(), nil)
			if c.prepare != "" {
				f.exec(c.prepare, f.userID)
			}
			if got := f.refresh(issued.Refresh, c.change); got.status != 400 || got.Error != c.code {
				t.Fatalf("got %+v, want %s", got, c.code)
			}
		})
	}
	f := newFlow(t)
	if got := f.refresh(f.exchange(f.approvedCode(), nil).Access, nil); got.Error != "invalid_grant" {
		t.Fatalf("access token used as refresh token: %+v", got)
	}
}

func TestLosingAccessKillsUnusedCodeForGood(t *testing.T) {
	for name, change := range map[string][2]string{
		"disabled": {"UPDATE users SET status = 'disabled' WHERE id = $1", "UPDATE users SET status = 'active' WHERE id = $1"},
		"demoted":  {"UPDATE users SET role = 'member' WHERE id = $1", "UPDATE users SET role = 'user' WHERE id = $1"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			code := f.approvedCode()
			f.exec(change[0], f.userID)
			f.exec(change[1], f.userID)
			if got := f.exchange(code, nil); got.Error != "invalid_grant" {
				t.Fatalf("code survived: %+v", got)
			}
		})
	}
}
