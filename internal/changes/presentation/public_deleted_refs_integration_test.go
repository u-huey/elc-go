//go:build integration

package presentation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	categorypresentation "github.com/u-huey/elc-go/internal/category/presentation"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
	productpresentation "github.com/u-huey/elc-go/internal/product/presentation"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectinfra "github.com/u-huey/elc-go/internal/project/infrastructure"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
	searchinfra "github.com/u-huey/elc-go/internal/search/infrastructure"
)

func TestPublicReadsDeletedRefs(t *testing.T) {
	p := newPool(t)
	ctx := context.Background()
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM products WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM categories WHERE slug LIKE $1",
			"DELETE FROM group_categories WHERE slug LIKE $1",
			"DELETE FROM brands WHERE slug LIKE $1",
		} {
			_, _ = p.conn.Exec(ctx, query, p.slug+"%")
		}
	})
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := p.conn.Exec(ctx, query, args...); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	insert := func(table, suffix string) string {
		t.Helper()
		return p.scalar("INSERT INTO "+table+" (name, slug) VALUES ($1::text, $1::text) RETURNING id", p.slug+suffix)
	}

	router := chi.NewRouter()
	auth := tokenIsRole{}
	projectpresentation.RegisterRoutes(router, projectpresentation.NewProjectHandler(projectinfra.NewPostgresProjectRepository(p.conn), p.svc), auth)
	categorypresentation.RegisterRoutes(router, categorypresentation.NewCategoryHandler(categorypresentation.NewCategoryStore(p.conn), p.svc), auth)
	projecttypepresentation.RegisterRoutes(router, projecttypepresentation.NewProjectTypeHandler(projecttypepresentation.NewProjectTypeStore(p.conn), p.svc), auth)
	productpresentation.RegisterRoutes(router, productpresentation.NewProductHandler(productinfra.NewPostgresProductRepository(p.conn), p.svc), auth)

	liveGroup, goneGroup := insert("group_categories", "-livegroup"), insert("group_categories", "-gonegroup")
	live, gone, orphan := insert("categories", "-livecat"), insert("categories", "-gonecat"), insert("categories", "-orphancat")
	brand := insert("brands", "-gonebrand")
	projectType := insert("project_type", "-gonetype")
	liveType := insert("project_type", "-livetype")
	exec("UPDATE categories SET group_id = $1 WHERE id = $2", liveGroup, live)
	exec("UPDATE categories SET group_id = $1 WHERE id = $2", goneGroup, orphan)
	exec("INSERT INTO project_type_category (project_type_id, category_id) VALUES ($1, $2)", liveType, orphan)

	project := p.scalar("INSERT INTO projects (title, slug, is_published, project_type_id) VALUES ($1, $1, true, $2) RETURNING id", p.slug+"-project", projectType)
	for _, category := range []string{live, gone, orphan} {
		exec("INSERT INTO project_category (project_id, category_id, condition) VALUES ($1, $2, 'new')", project, category)
	}
	product := p.scalar("INSERT INTO products (name, slug, brand_id, category_id, status) VALUES ($1, $1, $2, $3, 'published') RETURNING id", p.slug+"-product", brand, gone)

	exec("UPDATE categories SET deleted_at = now() WHERE id = $1", gone)
	exec("UPDATE group_categories SET deleted_at = now() WHERE id = $1", goneGroup)
	exec("UPDATE brands SET deleted_at = now() WHERE id = $1", brand)
	exec("UPDATE project_type SET deleted_at = now() WHERE id = $1", projectType)

	expect := func(role, path, body string, visitorWant, staffWant, hidden []string) {
		t.Helper()
		staff := role == "user" || role == "admin"
		want := visitorWant
		if staff {
			want = staffWant
		}
		for _, suffix := range want {
			if !strings.Contains(body, p.slug+suffix) {
				t.Errorf("%s as %q: %s missing in %s", path, role, suffix, body)
			}
		}
		if staff {
			return
		}
		for _, suffix := range hidden {
			if strings.Contains(body, p.slug+suffix) {
				t.Errorf("%s as %q: %s leaked in %s", path, role, suffix, body)
			}
		}
	}

	for _, role := range []string{"", "member", "user", "admin"} {
		for _, path := range []string{"/projects/" + project, "/projects/slug/" + p.slug + "-project", "/projects?limit=100&search=" + p.slug} {
			expect(role, path, publicGet(t, router, role, path),
				[]string{"-livecat", "-livegroup", "-orphancat"},
				[]string{"-livecat", "-livegroup", "-orphancat", "-gonecat", "-gonegroup", "-gonetype"},
				[]string{"-gonecat", "-gonegroup", "-gonetype"})
		}
		for _, path := range []string{"/categories/" + orphan, "/project-types/" + liveType} {
			expect(role, path, publicGet(t, router, role, path),
				[]string{"-orphancat"}, []string{"-orphancat", "-gonegroup"}, []string{"-gonegroup"})
		}
		for _, path := range []string{"/products/" + product, "/products/slug/" + p.slug + "-product", "/products?category_id=" + gone, "/products?category_ids=" + gone + "," + live} {
			expect(role, path, publicGet(t, router, role, path),
				[]string{"-product"}, []string{"-product", "-gonecat", "-gonebrand"}, []string{"-gonecat", "-gonebrand"})
		}
		req := httptest.NewRequest(http.MethodPost, "/products/by-ids", strings.NewReader(`{"ids":["`+product+`"]}`))
		if role != "" {
			req.Header.Set("Authorization", "Bearer "+role)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		expect(role, "/products/by-ids", rec.Body.String(),
			[]string{"-product"}, []string{"-product", "-gonecat", "-gonebrand"}, []string{"-gonecat", "-gonebrand"})
	}

	hits, err := searchinfra.NewProjectFinder(p.conn).Find(ctx, p.slug, 10)
	if err != nil || len(hits) != 1 {
		t.Fatalf("search: %v %v", hits, err)
	}
	if meta := hits[0].Meta; meta != nil && strings.Contains(*meta, "-gonetype") {
		t.Errorf("search meta: %s", *meta)
	}

	snapshot, err := projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore}.Snapshot(ctx, p.conn, project)
	if err != nil {
		t.Fatal(err)
	}
	data := fields(t, snapshot.Data)
	if categories := data["categories"].([]any); len(categories) != 3 || data["project_type_id"] != projectType {
		t.Errorf("snapshot: %v %v", categories, data["project_type_id"])
	}
}
