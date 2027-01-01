//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/changes/application"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/redirect/infrastructure"
)

type anyApprover struct{}

func (anyApprover) CanApprove(context.Context, string) (bool, error) { return true, nil }

type staffVerifier struct{ userID string }

func (v staffVerifier) Verify(string) (httpserver.Claims, error) {
	return httpserver.Claims{UserID: v.userID, Role: "super_admin"}, nil
}

// The admin API writes the draft; a visitor's URL changes only after publish.
func TestRedirectAPIDraftPreviewPublish(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var db, user string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&db); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(db, "_test") {
		t.Skipf("database %q is not a *_test database", db)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, name) VALUES ('zz-r17@example.test', 'x', 'Người Thử')
		ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name RETURNING id::text`).Scan(&user); err != nil {
		t.Fatal(err)
	}
	clean := func() {
		for _, q := range []string{
			`DELETE FROM redirect_drafts`,
			`DELETE FROM redirects WHERE from_path LIKE '/zz-r17-http%'`,
			`DELETE FROM urls WHERE path LIKE '/zz-r17-http%'`,
			`DELETE FROM redirect_history WHERE from_path LIKE '/zz-r17-http%'`,
			`DELETE FROM redirect_versions v WHERE NOT EXISTS (SELECT 1 FROM redirect_history h WHERE h.version_id = v.id)`,
		} {
			if _, err := pool.Exec(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(clean)

	var approver string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, name) VALUES ('zz-r17-duyet@example.test', 'x', 'Người Duyệt')
		ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name RETURNING id::text`).Scan(&approver); err != nil {
		t.Fatal(err)
	}
	changes := application.NewService(changesinfra.NewStore(pool), anyApprover{})
	changes.Register(ReleaseEntity, ReleaseChanges{Repo: NewReleaseStore})
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM content_changes WHERE requested_by = $1`, user)
	})

	router := chi.NewRouter()
	RegisterRoutes(router, NewHandler(infrastructure.NewPostgresRepository(pool), changes), staffVerifier{userID: user})
	call := func(method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer x")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, want)
		}
		out := map[string]any{}
		if rec.Body.Len() > 0 {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	urlState := func() string {
		var s string
		if err := pool.QueryRow(ctx, `SELECT COALESCE((SELECT status FROM urls WHERE path = '/zz-r17-http'), 'none')`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	call("POST", "/admin/redirects", `{"from_path":"/zz-r17-http","to_path":"/"}`, http.StatusAccepted)
	if s := urlState(); s != "none" {
		t.Fatalf("POST changed urls: %s", s)
	}
	if got := call("GET", "/admin/redirects/draft", "", http.StatusOK)["items"].([]any); len(got) != 1 || got[0].(map[string]any)["via"] != "admin" {
		t.Fatalf("draft = %v", got)
	}
	if p := call("POST", "/admin/redirects/draft/preview", "", http.StatusOK); p["committed"] != false || len(p["changes"].([]any)) != 1 {
		t.Fatalf("preview = %v", p)
	}
	if s := urlState(); s != "none" {
		t.Fatalf("preview changed urls: %s", s)
	}
	sent := call("POST", "/admin/redirects/draft/publish", `{"note":"thử"}`, http.StatusAccepted)
	if s := urlState(); s != "none" {
		t.Fatalf("publish request changed urls: %s", s)
	}
	if _, err := changes.Approve(ctx, sent["change_id"].(string), approver, 1); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if s := urlState(); s != "redirect" {
		t.Fatalf("after publish urls = %s", s)
	}
	if h := call("GET", "/admin/redirects/history?path=/zz-r17-http", "", http.StatusOK)["items"].([]any); len(h) != 1 {
		t.Fatalf("history = %v", h)
	}
	versions := call("GET", "/admin/redirects/versions", "", http.StatusOK)["items"].([]any)
	if len(versions) == 0 || versions[0].(map[string]any)["published_by_name"] != "Người Duyệt" {
		t.Fatalf("versions = %v", versions)
	}
	call("POST", "/admin/redirects/draft/publish", "", http.StatusBadRequest) // empty draft

	twin := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	const addTwin = `INSERT INTO redirects (from_path, to_path) VALUES ('/zz-r17-http-máy', '/a')`
	twin(addTwin)
	call("POST", "/admin/redirects", `{"from_path":"/zz-r17-http-máy","to_path":"/b"}`, http.StatusAccepted)
	wantMessage := func(what, got string) {
		t.Helper()
		if !strings.Contains(got, "/zz-r17-http-máy") || !strings.Contains(got, "đích khác nhau") {
			t.Errorf("%s does not name the path: %q", what, got)
		}
	}
	for _, step := range []string{"preview", "publish"} {
		refused := call("POST", "/admin/redirects/draft/"+step, "", http.StatusConflict)
		wantMessage(step, refused["message"].(string))
	}
	twin(`DELETE FROM redirects WHERE to_path = '/a'`)
	sent = call("POST", "/admin/redirects/draft/publish", "", http.StatusAccepted)
	twin(addTwin)
	_, err = changes.Approve(ctx, sent["change_id"].(string), approver, 1)
	var failed *apperr.AppError
	if !errors.As(err, &failed) || failed.Status != http.StatusConflict {
		t.Fatalf("approve: %v", err)
	}
	wantMessage("approve", failed.Message)
}
