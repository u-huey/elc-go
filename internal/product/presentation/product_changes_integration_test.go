//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	attributeinfra "github.com/u-huey/elc-go/internal/attribute/infrastructure"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
	"github.com/u-huey/elc-go/internal/product/infrastructure"
)

func TestProductWritesWaitForApproval(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	scalar := func(query string, args ...any) (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, query, args...).Scan(&out); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}
	stamp := time.Now().UnixNano()
	user := func(name string) string {
		return scalar("INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id",
			fmt.Sprintf("%s-%d@example.com", name, stamp))
	}
	writer, approver := user("writer"), user("approver")
	brandID := scalar("SELECT id FROM brands LIMIT 1")
	categoryID := scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	attributeID := scalar("INSERT INTO attribute_definitions (code, name, data_type) VALUES ($1, 'Pool', 'text') RETURNING id", fmt.Sprintf("it_pool_%d", stamp))
	slug := fmt.Sprintf("it-pool-%d", stamp)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM content_changes WHERE requested_by = $1", writer)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id IN ($1, $2)", writer, approver)
		_, _ = pool.Exec(ctx, "DELETE FROM products WHERE slug LIKE $1", slug+"%")
		_, _ = pool.Exec(ctx, "DELETE FROM attribute_definitions WHERE id = $1", attributeID)
		_, _ = pool.Exec(ctx, "DELETE FROM redirects WHERE from_path LIKE $1", "/san-pham/"+slug+"%")
		_, _ = pool.Exec(ctx, "DELETE FROM urls WHERE path LIKE $1", "/san-pham/"+slug+"%")
	})

	svc := changesapplication.NewService(changesinfra.NewStore(pool), anyApprover{})
	svc.Register(application.ProductEntity, ProductChanges{
		Repo: func(q db.Querier) domain.ProductRepository { return infrastructure.NewPostgresProductRepository(q) },
		Attributes: func(q db.Querier) attributedomain.AttributeDefinitionRepository {
			return attributeinfra.NewPostgresAttributeDefinitionRepository(q)
		},
	})
	router := chi.NewRouter()
	changespresentation.RegisterRoutes(router, changespresentation.NewHandler(svc), tokenIsUser{})

	call := func(actor, method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+actor)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, rec.Code, rec.Body)
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}
	submit := func(action changes.Action, id, payload string) *changes.Change {
		t.Helper()
		in := changesapplication.SubmitInput{EntityType: application.ProductEntity, EntityID: id, Action: action, Actor: writer}
		if payload != "" {
			in.Payload = json.RawMessage(payload)
		}
		c, err := svc.Submit(ctx, in)
		if err != nil {
			t.Fatalf("submit %s: %v", action, err)
		}
		return c
	}
	decide := func(c *changes.Change, want int) map[string]any {
		t.Helper()
		return call(approver, http.MethodPost, "/changes/"+c.ID+"/approve", fmt.Sprintf(`{"version":%d}`, c.Version), want)
	}
	state := func(id string) string {
		var out string
		_ = pool.QueryRow(ctx, "SELECT concat_ws('|', slug, status, deleted_at IS NOT NULL) FROM products WHERE id = $1", id).Scan(&out)
		return out
	}
	url := func(s string) (out string) {
		_ = pool.QueryRow(ctx, "SELECT concat_ws('|', status, target) FROM urls WHERE path = $1", "/san-pham/"+s).Scan(&out)
		return out
	}

	create := fmt.Sprintf(`{"category_id":%q,"brand_id":%q,"name":"Máy A","slug":%q,
		"images":[{"url":"https://img.example/a.webp","alt":"a"}],"highlights":["êm"],
		"options":[{"name":"Màu","values":["Trắng","Đen"]}],
		"variants":[
			{"mpn":"A-SET","sku":"A-SET","original_price":10,"is_active":true,"option_selections":[{"option_name":"Màu","value":"Đen"}],
			 "components":[{"component_index":1,"quantity":1,"role":"indoor"},{"component_index":2,"quantity":1,"role":"indoor"}]},
			{"mpn":"A-IN","sku":"A-IN","original_price":0,"is_component_only":true,"is_active":true},
			{"mpn":"A-OUT","sku":"A-OUT","original_price":0,"is_component_only":true,"is_active":true}],
		"attribute_values":[{"attribute_definition_id":%q,"value_text":"x"}]}`, categoryID, brandID, slug, attributeID)

	created := submit(changes.ActionCreate, "", create)
	twin := submit(changes.ActionCreate, "", create)
	id := created.EntityID
	if got := state(id); got != "" {
		t.Fatalf("create wrote early: %q", got)
	}
	call(writer, http.MethodPost, "/changes/"+created.ID+"/approve", `{"version":1}`, http.StatusForbidden)
	decide(created, http.StatusOK)
	if got := state(id); got != slug+"|published|f" {
		t.Fatalf("after create: %q", got)
	}
	if got := url(slug); got != "live" {
		t.Fatalf("url after create: %q", got)
	}
	if got := decide(twin, http.StatusConflict); got["code"] != "APPLY_FAILED" {
		t.Fatalf("duplicate slug: %v", got)
	}
	if got := call(approver, http.MethodGet, "/changes/"+twin.ID, "", http.StatusOK); got["status"] != "pending" {
		t.Fatalf("failed apply must stay pending: %v", got["status"])
	}

	update := submit(changes.ActionUpdate, id, fmt.Sprintf(`{"name":"Máy B","slug":%q}`, slug+"-b"))
	if got := state(id); got != slug+"|published|f" {
		t.Fatalf("update wrote early: %q", got)
	}
	detail := call(approver, http.MethodGet, "/changes/"+update.ID, "", http.StatusOK)
	before := detail["before"].(map[string]any)
	variants := before["variants"].([]any)
	set := variants[0].(map[string]any)
	if before["name"] != "Máy A" || before["slug"] != slug || before["status"] != "published" || len(variants) != 3 ||
		len(set["components"].([]any)) != 2 || set["option_selections"].([]any)[0].(map[string]any)["value"] != "Đen" {
		t.Fatalf("before: %v", before)
	}
	if _, leaked := set["cost_price"]; leaked {
		t.Fatal("before must not expose cost_price")
	}
	decide(update, http.StatusOK)
	if got := state(id); got != slug+"-b|published|f" {
		t.Fatalf("after update: %q", got)
	}
	if got := url(slug); got != "redirect|/san-pham/"+slug+"-b" {
		t.Fatalf("old url: %q", got)
	}

	stale := submit(changes.ActionArchive, id, "")
	if _, err := pool.Exec(ctx, "UPDATE products SET order_index = 7 WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if got := decide(stale, http.StatusConflict); got["code"] != "BASE_CHANGED" {
		t.Fatalf("stale: %v", got)
	}
	steps := []struct {
		action changes.Action
		want   string
	}{
		{changes.ActionArchive, "archived|f"},
		{changes.ActionUnarchive, "published|f"},
		{changes.ActionDelete, "published|t"},
		{changes.ActionRestore, "published|f"},
	}
	for _, step := range steps {
		previous := state(id)
		c := submit(step.action, id, "")
		if got := state(id); got != previous {
			t.Fatalf("%s wrote early: %q", step.action, got)
		}
		decide(c, http.StatusOK)
		if got := state(id); got != slug+"-b|"+step.want {
			t.Fatalf("after %s: %q", step.action, got)
		}
	}

	for _, action := range []changes.Action{changes.ActionRestore, changes.ActionUnarchive} {
		if _, err := svc.Submit(ctx, changesapplication.SubmitInput{EntityType: application.ProductEntity, EntityID: id, Action: action, Actor: writer}); err == nil {
			t.Fatalf("%s on a live published product must fail at submit", action)
		}
	}
}
