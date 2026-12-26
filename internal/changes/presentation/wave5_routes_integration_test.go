//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	contactpresentation "github.com/u-huey/elc-go/internal/contact/presentation"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func TestWave5WriteRoutesWaitForApproval(t *testing.T) {
	p, _, draft := newRedirectPool(t)
	q := p.conn
	p.svc.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	p.svc.Register(contactpresentation.ContactEntity, contactpresentation.ContactChanges{Repo: contactpresentation.NewContactStore})
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM branches WHERE slug LIKE $1",
			"DELETE FROM contacts WHERE value LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/chi-nhanh/' || $1",
		} {
			_, _ = q.Exec(context.Background(), query, p.slug+"%")
		}
	})

	router := chi.NewRouter()
	auth := tokenIsUser{}
	branchpresentation.RegisterRoutes(router, branchpresentation.NewBranchHandler(branchpresentation.NewBranchStore(q), p.svc), auth)
	contactpresentation.RegisterRoutes(router, contactpresentation.NewContactHandler(contactpresentation.NewContactStore(q), p.svc), auth)
	redirectpresentation.RegisterRoutes(router, redirectpresentation.NewHandler(redirectpresentation.NewReleaseStore(q), p.svc), auth)
	redirectpresentation.RegisterURLRoutes(router, redirectpresentation.NewURLHandler(redirectpresentation.NewURLStore(q), p.svc), auth)

	call := func(method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.writer)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, rec.Code, rec.Body)
		}
		out := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}
	approve := func(out map[string]any) {
		t.Helper()
		d, err := p.svc.Get(context.Background(), out["change_id"].(string), p.writer)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.approve(d.Change); err != nil {
			t.Fatalf("approve %s %s: %v", d.Change.Action, d.Change.EntityType, err)
		}
	}

	for _, kind := range []struct{ path, table, create, update string }{
		{"/branches", "branches", `{"name":"B","slug":"%s","address":"a","phone":"1","email":"a@b.co","maps_url":"https://maps.google.com/x",
			"maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>","description":{}}`, `{"name":"mới"}`},
		{"/contacts", "contacts", `{"type":"phone","value":"%s"}`, `{"label":"mới"}`},
	} {
		create := call(http.MethodPost, kind.path, fmt.Sprintf(kind.create, p.slug), http.StatusAccepted)
		if n := p.scalar("SELECT count(*) FROM "+kind.table+" WHERE id = $1", create["entity_id"]); n != "0" {
			t.Fatalf("%s: pending create wrote %s", kind.path, n)
		}
		approve(create)
		item := fmt.Sprintf("%s/%s", kind.path, create["entity_id"])
		live := "SELECT to_jsonb(t)::text FROM " + kind.table + " t WHERE id = $1"
		unchanged := func(method, path, body string) map[string]any {
			t.Helper()
			before := p.scalar(live, create["entity_id"])
			out := call(method, path, body, http.StatusAccepted)
			if got := p.scalar(live, create["entity_id"]); got != before {
				t.Fatalf("%s %s changed content before approval: %s", method, path, got)
			}
			return out
		}
		approve(unchanged(http.MethodPut, item, kind.update))
		approve(unchanged(http.MethodDelete, item, ""))
		call(http.MethodPut, kind.path+"/khong-phai-uuid", `{}`, http.StatusBadRequest)
		call(http.MethodPost, kind.path, `[]`, http.StatusBadRequest)
	}

	branch := call(http.MethodPost, "/branches", fmt.Sprintf(`{"name":"B","slug":"%s-o","address":"a","phone":"1","email":"a@b.co",
		"maps_url":"https://maps.google.com/x","maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>","description":{}}`, p.slug), http.StatusAccepted)
	item := fmt.Sprintf("/branches/%s", branch["entity_id"])
	call(http.MethodPut, item+"/order", `{"order_index":1}`, http.StatusConflict)
	approve(branch)
	call(http.MethodPut, item, `{"name":"đang chờ"}`, http.StatusAccepted)
	approve(call(http.MethodPut, item+"/order", `{"order_index":5}`, http.StatusAccepted))
	if got := p.scalar("SELECT concat_ws('|', name, order_index) FROM branches WHERE id = $1", branch["entity_id"]); got != "đang chờ|5" {
		t.Errorf("order must keep the pending edit: %s", got)
	}

	path := "/" + p.slug
	draft(p.writer, path, "/")
	published := "SELECT count(*) FROM redirects WHERE from_path = $1"
	release := call(http.MethodPost, "/admin/redirects/draft/publish", "", http.StatusAccepted)
	if release["entity_id"] != redirectpresentation.ReleaseID || p.scalar(published, path) != "0" {
		t.Fatalf("publish must wait: %v", release)
	}
	approve(release)
	if p.scalar(published, path) != "1" {
		t.Error("approved release not published")
	}

	gone := "/" + p.slug + "-url"
	p.scalar("INSERT INTO urls (path, status) VALUES ($1, 'undecided') RETURNING path", gone)
	decision := call(http.MethodPut, "/admin/urls/decision", fmt.Sprintf(`{"path":"%s","decision":"gone"}`, gone), http.StatusAccepted)
	status := "SELECT status FROM urls WHERE path = $1"
	if got := p.scalar(status, gone); got != "undecided" {
		t.Fatalf("decision must wait: %s", got)
	}
	approve(decision)
	if got := p.scalar(status, gone); got != "gone" {
		t.Errorf("approved: %s", got)
	}
}
