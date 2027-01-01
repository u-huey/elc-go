//go:build integration

package presentation

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/infrastructure"
)

const readWrite = "elc.read elc.write"

func (f *flow) shownScopes(id string) string {
	f.t.Helper()
	status, body := f.admin(http.MethodGet, id, f.userID)
	if status != http.StatusOK {
		f.t.Fatalf("show: %d %v", status, body)
	}
	return strings.Trim(fmt.Sprint(body["scopes"]), "[]")
}

func (f *flow) grantedScopes(access string) string {
	f.t.Helper()
	identity, err := application.NewService(infrastructure.NewRepository(f.tx)).Authenticate(context.Background(), access)
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Join(identity.Scopes, " ")
}

func TestConsentShowsAskedScopes(t *testing.T) {
	for _, c := range []struct {
		writes      bool
		asked, want string
	}{
		{true, readWrite, readWrite},
		{true, "elc.write elc.read offline_access", readWrite},
		{true, "elc.read", "elc.read"},
		{true, "", "elc.read"},
		{false, readWrite, "elc.read"},
	} {
		t.Run(fmt.Sprintf("writes %v, asked %q", c.writes, c.asked), func(t *testing.T) {
			f := newFlowWith(t, c.writes)
			if got := f.shownScopes(f.requestIDFor(c.asked)); got != c.want {
				t.Errorf("shown %q, want %q", got, c.want)
			}
		})
	}
}

func TestWriteIsGrantedOnlyWhenTicked(t *testing.T) {
	for sent, want := range map[string]string{
		`{"allow_write":true}`:  readWrite,
		`{"allow_write":false}`: "elc.read",
		`{"allow_write":null}`:  "elc.read",
		`{}`:                    "elc.read",
		``:                      "elc.read",
	} {
		t.Run("body "+sent, func(t *testing.T) {
			f := newFlowWith(t, true)
			status, body := f.adminWith(http.MethodPost, f.requestIDFor(readWrite)+"/approve", f.userID, sent)
			if status != http.StatusOK {
				t.Fatalf("approve: %d %v", status, body)
			}
			first := f.exchange(f.callbackParams(body).Get("code"), map[string]string{"scope": readWrite})
			second := f.refresh(first.Refresh, map[string]string{"scope": readWrite})
			if first.Scope != want || second.Scope != want || f.grantedScopes(second.Access) != want {
				t.Errorf("token %q, refreshed %q, want %q", first.Scope, second.Scope, want)
			}
		})
	}
}

func TestRefusedApprovalLeavesRequestWaiting(t *testing.T) {
	for name, c := range map[string]struct {
		asked, sent string
		turnOff     bool
	}{
		"not asked":  {asked: "elc.read", sent: `{"allow_write":true}`},
		"turned off": {asked: readWrite, sent: `{"allow_write":true}`, turnOff: true},
		"not a bool": {asked: readWrite, sent: `{"allow_write":"true"}`},
		"not json":   {asked: readWrite, sent: `allow`},
		"cut short":  {asked: readWrite, sent: `{"allow_write":true`},
		"too large":  {asked: readWrite, sent: `{"x":"` + strings.Repeat("a", maxApprovalBytes) + `","allow_write":true}`},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlowWith(t, true)
			id := f.requestIDFor(c.asked)
			if c.turnOff {
				f.serve(false)
			}
			if status, body := f.adminWith(http.MethodPost, id+"/approve", f.userID, c.sent); status != 400 || body["code"] != "VALIDATION_ERROR" {
				t.Fatalf("refused: %d %v", status, body)
			}
			if status, body := f.admin(http.MethodPost, id+"/approve", f.userID); status != http.StatusOK {
				t.Fatalf("read only afterwards: %d %v", status, body)
			}
		})
	}
}

func TestMetadataOffersWriteOnlyWhenOn(t *testing.T) {
	for writes, want := range map[bool]string{true: `"scopes_supported":["elc.read","elc.write"]`, false: `"scopes_supported":["elc.read"]`} {
		t.Run(fmt.Sprintf("writes %v", writes), func(t *testing.T) {
			f := newFlowWith(t, writes)
			for _, path := range []string{"oauth-protected-resource", "oauth-protected-resource/mcp", "oauth-authorization-server"} {
				w := httptest.NewRecorder()
				f.server.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/.well-known/"+path, nil))
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("%s = %s", path, w.Body)
				}
			}
		})
	}
}
