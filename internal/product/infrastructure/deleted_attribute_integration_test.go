//go:build integration

package infrastructure

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/domain"
)

func TestRangeFilterAndFacetIgnoreADeletedAttributeOfTheSameCode(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	t.Cleanup(pool.Close)
	code := fmt.Sprintf("deleted-%d", time.Now().UnixNano())
	id := func(query string, args ...any) (got string) {
		t.Helper()
		if err := pool.QueryRow(ctx, query, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	category := id("INSERT INTO categories (name, slug) VALUES ($1, $1) RETURNING id", code+"-cat")
	brand := id("INSERT INTO brands (name, slug) VALUES ($1, $1) RETURNING id", code+"-brand")
	t.Cleanup(func() {
		for _, query := range []string{"DELETE FROM products WHERE slug LIKE $1 || '%'", "DELETE FROM attribute_definitions WHERE code = $1",
			"DELETE FROM categories WHERE slug = $1 || '-cat'", "DELETE FROM brands WHERE slug = $1 || '-brand'"} {
			if _, err := pool.Exec(context.Background(), query, code); err != nil {
				t.Error(err)
			}
		}
	})
	seed := func(slug string, value float64, deletedAt *time.Time) string {
		t.Helper()
		attribute := id("INSERT INTO attribute_definitions (code, name, data_type, deleted_at) VALUES ($1, $1, 'number', $2) RETURNING id", code, deletedAt)
		product := id("INSERT INTO products (name, slug, category_id, brand_id) VALUES ($1, $1, $2, $3) RETURNING id", slug, category, brand)
		id("INSERT INTO product_attribute_values (product_id, attribute_definition_id, value_number) VALUES ($1, $2, $3) RETURNING id", product, attribute, value)
		return product
	}
	now := time.Now()
	seed(code+"-old", 9, &now)
	live := seed(code+"-new", 2, nil)
	repo := NewPostgresProductRepository(pool)
	list := func(low, high float64) *domain.ProductListResult {
		t.Helper()
		result, err := repo.GetAll(ctx, domain.ProductFilter{CategoryID: &category, AttributeRanges: map[string][2]*float64{code: {&low, &high}}})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	if got := list(8, 10); got.TotalCount != 0 {
		t.Errorf("range 8-10 matches %d products through the deleted attribute", got.TotalCount)
	}
	got := list(1, 3)
	if got.TotalCount != 1 || got.Products[0].ID() != live {
		t.Errorf("range 1-3 = %d products", got.TotalCount)
	}
	found := false
	for _, facet := range got.Facets.Attributes {
		if facet.Code != code {
			continue
		}
		found = true
		if *facet.Min != 2 || *facet.Max != 2 {
			t.Errorf("facet = %v-%v, want 2-2", *facet.Min, *facet.Max)
		}
	}
	if !found {
		t.Error("no facet for the live attribute")
	}
}
