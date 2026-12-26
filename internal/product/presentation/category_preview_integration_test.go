//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/infrastructure"
)

func TestPreviewByCategoryMatchesPerCategoryList(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	insert := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, query+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	category := func(slug string) string {
		return insert("INSERT INTO categories (name, slug) VALUES ($1, $1)", slug)
	}
	live, gone := category("preview-live"), category("preview-gone")
	brand := insert("INSERT INTO brands (name, slug, logo_url) VALUES ('preview-brand', 'preview-brand', '')")
	goneBrand := insert("INSERT INTO brands (name, slug, logo_url) VALUES ('preview-gone-brand', 'preview-gone-brand', '')")
	product := func(slug, categoryID, brandID, status string, featured bool, order int) {
		insert(`INSERT INTO products (category_id, brand_id, name, slug, status, is_featured, order_index)
			VALUES ($1, $2, $3, $3, $4, $5, $6)`, categoryID, brandID, slug, status, featured, order)
	}
	product("preview-a", live, brand, "published", false, 2)
	product("preview-b", live, goneBrand, "published", false, 1)
	product("preview-c", live, brand, "published", true, 9)
	product("preview-d", live, brand, "published", false, 3)
	product("preview-draft", live, brand, "draft", true, 0)
	product("preview-deleted", live, brand, "published", true, 0)
	product("preview-in-gone", gone, brand, "published", false, 1)
	for _, q := range []string{
		"UPDATE products SET deleted_at = now() WHERE slug = 'preview-deleted'",
		"UPDATE brands SET deleted_at = now() WHERE slug = 'preview-gone-brand'",
		"UPDATE categories SET deleted_at = now() WHERE slug = 'preview-gone'",
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM products WHERE slug LIKE 'preview-%'",
			"DELETE FROM brands WHERE slug LIKE 'preview-%'",
			"DELETE FROM categories WHERE slug LIKE 'preview-%'",
		} {
			_, _ = pool.Exec(ctx, q)
		}
	})

	router := chi.NewRouter()
	RegisterRoutes(router, NewProductHandler(infrastructure.NewPostgresProductRepository(pool), nil), fakeVerifier{})
	get := func(path string, into any) {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d %s", path, rec.Code, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}

	var preview struct {
		Data []struct {
			CategoryID string           `json:"category_id"`
			TotalCount int              `json:"total_count"`
			Products   []map[string]any `json:"products"`
		} `json:"data"`
	}
	get("/products/preview/by-category?limit=3", &preview)
	var list struct {
		Data       []map[string]any `json:"data"`
		TotalCount int              `json:"total_count"`
	}
	get("/products?category_id="+live+"&status=published&limit=3&offset=0", &list)

	found := false
	for _, section := range preview.Data {
		if section.CategoryID == gone {
			t.Fatal("deleted category is listed")
		}
		if section.CategoryID != live {
			continue
		}
		found = true
		if section.TotalCount != 4 || section.TotalCount != list.TotalCount {
			t.Fatalf("total %d, list %d", section.TotalCount, list.TotalCount)
		}
		if !reflect.DeepEqual(section.Products, list.Data) {
			t.Fatalf("products differ:\n%v\n%v", section.Products, list.Data)
		}
		if section.Products[1]["slug"] != "preview-b" || section.Products[1]["brand"] != nil {
			t.Fatalf("deleted brand is visible: %v", section.Products[1])
		}
	}
	if !found {
		t.Fatal("category missing")
	}
}
