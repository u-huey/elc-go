//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"

	attributepresentation "github.com/u-huey/elc-go/internal/attribute/presentation"
	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changeshttp "github.com/u-huey/elc-go/internal/changes/presentation"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func TestOpenChangeIsNotOverwrittenByOthers(t *testing.T) {
	p, _, draft := newRedirectPool(t)
	ctx := context.Background()
	p.svc.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	p.svc.Register(attributepresentation.AttributeEntity, attributepresentation.AttributeChanges{Repo: attributepresentation.NewAttributeStore})
	other := p.scalar("INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id", "second-"+p.slug+"@example.com")
	t.Cleanup(func() {
		_, _ = p.conn.Exec(ctx, "DELETE FROM content_changes WHERE requested_by = $1", other)
		_, _ = p.conn.Exec(ctx, "DELETE FROM users WHERE id = $1", other)
		_, _ = p.conn.Exec(ctx, "DELETE FROM branches WHERE slug LIKE $1", p.slug+"%")
		_, _ = p.conn.Exec(ctx, "DELETE FROM attribute_definitions WHERE code LIKE $1", p.slug+"%")
		_, _ = p.conn.Exec(ctx, "DELETE FROM urls WHERE path LIKE '/chi-nhanh/' || $1", p.slug+"%")
	})

	router := chi.NewRouter()
	auth := tokenIsUser{}
	branchpresentation.RegisterRoutes(router, branchpresentation.NewBranchHandler(branchpresentation.NewBranchStore(p.conn), p.svc), auth)
	attributepresentation.RegisterRoutes(router, attributepresentation.NewAttributeDefinitionHandler(attributepresentation.NewAttributeStore(p.conn), p.svc), auth)
	redirectpresentation.RegisterRoutes(router, redirectpresentation.NewHandler(redirectpresentation.NewReleaseStore(p.conn), p.svc), auth)
	changeshttp.RegisterRoutes(router, changeshttp.NewHandler(p.svc), auth)

	call := func(actor, method, path, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+actor)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		out := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	stored := func(id any) string {
		return p.scalar("SELECT concat_ws('|', payload, version, authors, status) FROM content_changes WHERE id = $1", id)
	}
	blocked := func(method, path, body string, id any) {
		t.Helper()
		before := stored(id)
		status, out := call(other, method, path, body)
		if status != http.StatusConflict || out["code"] != "OPEN_BY_OTHER" || !strings.Contains(fmt.Sprint(out["message"]), "chỉ người soạn") {
			t.Errorf("%s %s: want 409 OPEN_BY_OTHER, got %d %v", method, path, status, out)
		}
		if got := stored(id); got != before {
			t.Errorf("%s %s overwrote: %s -> %s", method, path, before, got)
		}
	}
	ok := func(method, path, body string) map[string]any {
		t.Helper()
		status, out := call(p.writer, method, path, body)
		if status >= 300 {
			t.Fatalf("%s %s: %d %v", method, path, status, out)
		}
		return out
	}

	branch := p.apply(branchpresentation.BranchEntity, changes.ActionCreate, "", fmt.Sprintf(`{"name":"B","slug":"%s","address":"a","phone":"1","email":"a@b.co",
		"maps_url":"https://maps.google.com/x","maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>","description":{}}`, p.slug))
	item := "/branches/" + branch.EntityID
	pending := ok(http.MethodPut, item, `{"name":"của người soạn"}`)["change_id"]
	blocked(http.MethodPut, item, `{"name":"đè"}`, pending)
	blocked(http.MethodDelete, item, "", pending)
	blocked(http.MethodPut, item+"/order", `{"order_index":9}`, pending)
	blocked(http.MethodPut, "/changes/"+fmt.Sprint(pending), `{"version":1,"payload":{"name":"đè"}}`, pending)
	ok(http.MethodPut, item+"/order", `{"order_index":2}`)
	ok(http.MethodPut, "/changes/"+fmt.Sprint(pending), `{"version":2,"payload":{"name":"sửa lại"}}`)

	attribute := p.apply(attributepresentation.AttributeEntity, changes.ActionCreate, "", fmt.Sprintf(`{"code":"%s","name":"A","data_type":"text"}`, p.slug))
	seeded := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	attach := "/attribute-definitions/" + attribute.EntityID + "/categories"
	body := fmt.Sprintf(`{"category_ids":["%s"]}`, seeded)
	attached := ok(http.MethodPost, attach, body)["change_id"]
	blocked(http.MethodPost, attach, body, attached)
	blocked(http.MethodDelete, attach+"/"+seeded, "", attached)

	draft(p.writer, "/"+p.slug, "/")
	release := ok(http.MethodPost, "/admin/redirects/draft/publish", "")["change_id"]
	blocked(http.MethodPost, "/admin/redirects/draft/publish", "", release)

	statuses := make(chan int, 2)
	var wg sync.WaitGroup
	_, _ = p.conn.Exec(ctx, "UPDATE content_changes SET status = 'withdrawn' WHERE id = $1", pending)
	for _, actor := range []string{p.writer, other} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			status, _ := call(actor, http.MethodPut, item, `{"name":"`+actor+`"}`)
			statuses <- status
		}()
	}
	wg.Wait()
	if a, b := <-statuses, <-statuses; a+b != http.StatusAccepted+http.StatusConflict {
		t.Errorf("race: %d %d", a, b)
	}
}
