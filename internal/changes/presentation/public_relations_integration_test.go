//go:build integration

package presentation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
	projectinfra "github.com/u-huey/elc-go/internal/project/infrastructure"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

func publicGet(t *testing.T, router http.Handler, role, path string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if role != "" {
		req.Header.Set("Authorization", "Bearer "+role)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s as %q: %d %s", path, role, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestPublicReadsProjectRelations(t *testing.T) {
	p := newPool(t)
	t.Cleanup(func() {
		for _, query := range []string{"DELETE FROM projects WHERE slug LIKE $1", "DELETE FROM services WHERE slug LIKE $1"} {
			_, _ = p.conn.Exec(context.Background(), query, p.slug+"%")
		}
	})
	router := chi.NewRouter()
	projectpresentation.RegisterRoutes(router, projectpresentation.NewProjectHandler(projectinfra.NewPostgresProjectRepository(p.conn), p.svc), tokenIsRole{})

	project := p.scalar("INSERT INTO projects (title, slug, is_published) VALUES ($1, $1, true) RETURNING id", p.slug)
	for slug, state := range map[string]string{"-live": "true, NULL", "-draft": "false, NULL", "-gone": "true, now()"} {
		id := p.scalar("INSERT INTO services (title, slug, is_published, deleted_at) VALUES ($1, $1, "+state+") RETURNING id", p.slug+slug)
		p.scalar("INSERT INTO project_service (project_id, service_id) VALUES ($1, $2) RETURNING service_id", project, id)
	}

	for _, path := range []string{"/projects/" + project, "/projects/slug/" + p.slug, "/projects?limit=100&search=" + p.slug} {
		for _, role := range []string{"", "member"} {
			body := publicGet(t, router, role, path)
			if !strings.Contains(body, p.slug+"-live") || strings.Contains(body, p.slug+"-draft") || strings.Contains(body, p.slug+"-gone") {
				t.Errorf("%s as %q: %s", path, role, body)
			}
		}
		for _, role := range []string{"user", "admin"} {
			body := publicGet(t, router, role, path)
			for _, slug := range []string{"-live", "-draft", "-gone"} {
				if !strings.Contains(body, p.slug+slug) {
					t.Errorf("%s as %s: %s missing", path, role, slug)
				}
			}
		}
	}

	snapshot, err := projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore}.Snapshot(context.Background(), p.conn, project)
	if err != nil {
		t.Fatal(err)
	}
	if ids := fields(t, snapshot.Data)["service_ids"].([]any); len(ids) != 3 {
		t.Errorf("snapshot service_ids: %v", ids)
	}
}

func TestPublicReadsFAQs(t *testing.T) {
	p := newPool(t)
	tables := []string{"services", "news", "branches", "pages", "projects", "brands", "categories", "group_categories", "hp_pages", "products"}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = p.conn.Exec(ctx, "DELETE FROM faqs WHERE question LIKE $1", p.slug+"%")
		for _, table := range tables {
			column := "slug"
			if table == "products" {
				column = "name"
			}
			_, _ = p.conn.Exec(ctx, "DELETE FROM "+table+" WHERE "+column+" LIKE $1", p.slug+"%")
		}
	})
	router := chi.NewRouter()
	faqpresentation.RegisterRoutes(router, faqpresentation.NewFAQHandler(faqpresentation.NewFAQStore(p.conn), p.svc), tokenIsRole{})

	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	for _, m := range []struct {
		owner, table, insert string
		args                 []any
		draft, live          string
	}{
		{"service", "services", "INSERT INTO services (title, slug) VALUES ($1, $1)", nil, "is_published = false", "is_published = true"},
		{"news", "news", "INSERT INTO news (title, slug) VALUES ($1, $1)", nil, "is_published = false", "is_published = true"},
		{"branch", "branches", "INSERT INTO branches (name, slug, address, phone, email, maps_url, maps_embed, description) VALUES ($1, $1, 'a', '0900000000', 'x', 'x', 'x', '{}')", nil, "is_published = false", "is_published = true"},
		{"page", "pages", "INSERT INTO pages (title, slug) VALUES ($1, $1)", nil, "is_published = false", "is_published = true"},
		{"project", "projects", "INSERT INTO projects (title, slug) VALUES ($1, $1)", nil, "is_published = false", "is_published = true"},
		{"product", "products", "INSERT INTO products (name, slug, brand_id, category_id) VALUES ($1, $1, $2, $3)", []any{brand, category}, "status = 'draft'", "status = 'published'"},
		{"brand", "brands", "INSERT INTO brands (name, slug) VALUES ($1, $1)", nil, "", ""},
		{"category", "categories", "INSERT INTO categories (name, slug) VALUES ($1, $1)", nil, "", ""},
		{"group", "group_categories", "INSERT INTO group_categories (name, slug) VALUES ($1, $1)", nil, "", ""},
		{"hp_page", "hp_pages", "INSERT INTO hp_pages (name, slug) VALUES ($1, $1)", nil, "", ""},
	} {
		slug := p.slug + "-" + strings.ReplaceAll(m.owner, "_", "-")
		id := p.scalar(m.insert+" RETURNING id", append([]any{slug}, m.args...)...)
		question := slug + "-hoi"
		p.scalar("INSERT INTO faqs (owner_type, owner_id, question, answer, is_published) VALUES ($1, $2, $3, 'a', true) RETURNING id", m.owner, id, question)
		path := "/faqs/" + m.owner + "/" + id
		set := func(assignments string) {
			t.Helper()
			if _, err := p.conn.Exec(context.Background(), "UPDATE "+m.table+" SET "+assignments+" WHERE id = $1", id); err != nil {
				t.Fatalf("%s: %v", m.owner, err)
			}
		}
		expect := func(state string, public bool) {
			t.Helper()
			for _, role := range []string{"", "member"} {
				if body := publicGet(t, router, role, path); strings.Contains(body, question) != public {
					t.Errorf("%s %s as %q: %s", m.owner, state, role, body)
				}
			}
			for _, role := range []string{"user", "admin"} {
				if body := publicGet(t, router, role, path); !strings.Contains(body, question) {
					t.Errorf("%s %s as %s: %s", m.owner, state, role, body)
				}
			}
		}

		if m.draft != "" {
			set(m.draft)
			expect("draft", false)
			set(m.live)
		}
		expect("live", true)
		set("deleted_at = now()")
		expect("deleted", false)
	}
}
