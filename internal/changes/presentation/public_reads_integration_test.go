//go:build integration

package presentation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	attributepresentation "github.com/u-huey/elc-go/internal/attribute/presentation"
	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	brandpresentation "github.com/u-huey/elc-go/internal/brand/presentation"
	categorypresentation "github.com/u-huey/elc-go/internal/category/presentation"
	grouppresentation "github.com/u-huey/elc-go/internal/group/presentation"
	hppagepresentation "github.com/u-huey/elc-go/internal/hp-page/presentation"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	pagepresentation "github.com/u-huey/elc-go/internal/page/presentation"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
	productpresentation "github.com/u-huey/elc-go/internal/product/presentation"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
)

type tokenIsRole struct{}

func (tokenIsRole) Verify(token string) (httpserver.Claims, error) {
	return httpserver.Claims{UserID: token, Role: token}, nil
}

func TestPublicReadsNeedPermission(t *testing.T) {
	p := newContentPool(t)
	q := p.conn
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM product_lines WHERE code LIKE $1",
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM branches WHERE slug LIKE $1",
			"DELETE FROM hp_pages WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
		} {
			_, _ = q.Exec(context.Background(), query, p.slug+"%")
		}
	})

	router := chi.NewRouter()
	auth := tokenIsRole{}
	newspresentation.RegisterRoutes(router, newspresentation.NewNewsHandler(newspresentation.NewNewsStore(q), p.svc), auth)
	pagepresentation.RegisterRoutes(router, pagepresentation.NewPageHandler(pagepresentation.NewPageStore(q), p.svc), auth)
	servicepresentation.RegisterRoutes(router, servicepresentation.NewServiceHandler(servicepresentation.NewServiceStore(q), p.svc), auth)
	branchpresentation.RegisterRoutes(router, branchpresentation.NewBranchHandler(branchpresentation.NewBranchStore(q), p.svc), auth)
	brandpresentation.RegisterRoutes(router, brandpresentation.NewBrandHandler(brandpresentation.NewBrandStore(q), p.svc), auth)
	categorypresentation.RegisterRoutes(router, categorypresentation.NewCategoryHandler(categorypresentation.NewCategoryStore(q), p.svc), auth)
	grouppresentation.RegisterRoutes(router, grouppresentation.NewGroupHandler(grouppresentation.NewGroupStore(q), p.svc), auth)
	attributepresentation.RegisterRoutes(router, attributepresentation.NewAttributeDefinitionHandler(attributepresentation.NewAttributeStore(q), p.svc), auth)
	hppagepresentation.RegisterRoutes(router, hppagepresentation.NewHpPageHandler(hppagepresentation.NewHpPageStore(q), p.svc), auth)
	productpresentation.RegisterProductLineRoutes(router, productpresentation.NewProductLineHandler(productinfra.NewPostgresProductLineRepository(q), p.svc), auth)

	projecttypepresentation.RegisterRoutes(router, projecttypepresentation.NewProjectTypeHandler(projecttypepresentation.NewProjectTypeStore(q), p.svc), auth)

	get := func(role, path string) (int, string) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if role != "" {
			req.Header.Set("Authorization", "Bearer "+role)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	visitors := []string{"", "member"}
	staff := []string{"user", "admin", "super_admin"}
	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")
	category := p.scalar("SELECT id FROM categories LIMIT 1")

	for _, m := range []struct {
		path, insert string
		args         []any
		count        bool
	}{
		{"/news", "INSERT INTO news (title, slug, is_published, deleted_at) VALUES ($1, $1, true, now())", nil, true},
		{"/pages", "INSERT INTO pages (title, slug, is_published, deleted_at) VALUES ($1, $1, true, now())", nil, true},
		{"/services", "INSERT INTO services (title, slug, is_published, deleted_at) VALUES ($1, $1, true, now())", nil, true},
		{"/project-types", "INSERT INTO project_type (name, slug, deleted_at) VALUES ($1::text, $1::text, now())", nil, true},
		{"/brands", "INSERT INTO brands (name, slug, deleted_at) VALUES ($1, $1, now())", nil, false},
		{"/categories", "INSERT INTO categories (name, slug, deleted_at) VALUES ($1, $1, now())", nil, true},
		{"/groups", "INSERT INTO group_categories (name, slug, deleted_at) VALUES ($1, $1, now())", nil, false},
		{"/attribute-definitions", "INSERT INTO attribute_definitions (code, name, data_type, deleted_at) VALUES ($1, $1, 'text', now())", nil, false},
		{"/hp-pages", "INSERT INTO hp_pages (name, slug, deleted_at) VALUES ($1, $1, now())", nil, false},
		{"/product-lines", "INSERT INTO product_lines (code, name, brand_id, category_id, deleted_at) VALUES ($1, $1, $2, $3, now())", []any{brand, category}, false},
	} {
		slug := p.slug + "-del" + strings.ReplaceAll(m.path, "/", "-")
		if _, err := q.Exec(context.Background(), m.insert, append([]any{slug}, m.args...)...); err != nil {
			t.Fatalf("%s: %v", m.path, err)
		}
		list := m.path + "?include_deleted=true&limit=100&search=" + slug
		for _, role := range visitors {
			if code, body := get(role, list); code != http.StatusOK || strings.Contains(body, slug) {
				t.Errorf("%s as %q: deleted row visible (%d)", m.path, role, code)
			}
			if m.count {
				if _, body := get(role, m.path+"/count?include_deleted=true&search="+slug); !strings.Contains(body, `"count":0`) {
					t.Errorf("%s/count as %q: %s", m.path, role, body)
				}
			}
		}
		for _, role := range staff {
			if code, body := get(role, list); code != http.StatusOK || !strings.Contains(body, slug) {
				t.Errorf("%s as %s: deleted row missing (%d)", m.path, role, code)
			}
		}
	}

	for _, m := range []struct{ path, insert string }{
		{"/news", "INSERT INTO news (title, slug, is_published) VALUES ($1, $1, false) RETURNING id"},
		{"/pages", "INSERT INTO pages (title, slug, is_published) VALUES ($1, $1, false) RETURNING id"},
		{"/services", "INSERT INTO services (title, slug, is_published) VALUES ($1, $1, false) RETURNING id"},
		{"/branches", "INSERT INTO branches (name, slug, address, phone, email, maps_url, maps_embed, description, is_published) VALUES ($1, $1, 'a', '0900000000', 'x', 'x', 'x', '{}', false) RETURNING id"},
	} {
		slug := p.slug + "-draft" + strings.ReplaceAll(m.path, "/", "-")
		id := p.scalar(m.insert, slug)
		query := "?limit=100&search=" + slug
		for _, role := range visitors {
			for _, list := range []string{m.path + query, m.path + query + "&is_published=false"} {
				if code, body := get(role, list); code != http.StatusOK || strings.Contains(body, slug) {
					t.Errorf("%s as %q: draft visible (%d)", list, role, code)
				}
			}
			for _, one := range []string{m.path + "/" + id, m.path + "/slug/" + slug} {
				if code, _ := get(role, one); code != http.StatusNotFound {
					t.Errorf("%s as %q: want 404, got %d", one, role, code)
				}
			}
		}
		for _, role := range staff {
			for _, read := range []string{m.path + query, m.path + "/" + id, m.path + "/slug/" + slug} {
				if code, body := get(role, read); code != http.StatusOK || !strings.Contains(body, slug) {
					t.Errorf("%s as %s: draft missing (%d)", read, role, code)
				}
			}
		}
		if _, err := q.Exec(context.Background(), "UPDATE "+strings.TrimPrefix(m.path, "/")+" SET is_published = true WHERE id = $1", id); err != nil {
			t.Fatal(err)
		}
		for _, read := range []string{m.path + query, m.path + "/" + id, m.path + "/slug/" + slug} {
			if code, body := get("", read); code != http.StatusOK || !strings.Contains(body, slug) {
				t.Errorf("%s: published row missing for visitors (%d)", read, code)
			}
		}
	}
}
