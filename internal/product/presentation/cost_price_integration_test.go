//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	attributeinfra "github.com/u-huey/elc-go/internal/attribute/infrastructure"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/domain"
	"github.com/u-huey/elc-go/internal/product/infrastructure"
)

func TestUpdateKeepsCostPriceUnlessSent(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	var brandID, categoryID string
	if err := pool.QueryRow(ctx, "SELECT b.id, c.id FROM brands b, categories c WHERE c.slug = 'seed-danh-muc' LIMIT 1").Scan(&brandID, &categoryID); err != nil {
		t.Fatalf("seed: %v", err)
	}
	id := uuid.NewString()
	code := fmt.Sprintf("it-cost-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
		_, _ = pool.Exec(ctx, "DELETE FROM urls WHERE path = $1", "/san-pham/"+code)
	})

	module := ProductChanges{
		Repo: func(q db.Querier) domain.ProductRepository { return infrastructure.NewPostgresProductRepository(q) },
		Attributes: func(q db.Querier) attributedomain.AttributeDefinitionRepository {
			return attributeinfra.NewPostgresAttributeDefinitionRepository(q)
		},
	}
	apply := func(action changes.Action, payload string) {
		t.Helper()
		if err := module.Apply(ctx, pool, action, id, json.RawMessage(payload)); err != nil {
			t.Fatalf("%s %s: %v", action, payload, err)
		}
	}
	costs := func() (out string) {
		t.Helper()
		err := pool.QueryRow(ctx, `SELECT string_agg(right(mpn, 1) || '=' || COALESCE(cost_price::text, 'null'), ' ' ORDER BY mpn)
			FROM product_variants WHERE product_id = $1 AND deleted_at IS NULL`, id).Scan(&out)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	variants := func(a, b, c string) string {
		return fmt.Sprintf(`{"variants":[
			{"mpn":"%[1]s-A","original_price":10,"is_default":true,"is_active":true%[2]s},
			{"mpn":"%[1]s-B","original_price":10,"is_active":true%[3]s},
			{"mpn":"%[1]s-C","original_price":10,"is_active":true%[4]s}]}`, code, a, b, c)
	}

	create := fmt.Sprintf(`{"category_id":%q,"brand_id":%q,"name":"Giá vốn","slug":%q,"variants":[
		{"mpn":"%[3]s-A","original_price":10,"cost_price":1,"is_default":true,"is_active":true},
		{"mpn":"%[3]s-B","original_price":10,"cost_price":2,"is_active":true},
		{"mpn":"%[3]s-C","original_price":10,"cost_price":3,"is_active":true}]}`, categoryID, brandID, code)
	apply(changes.ActionCreate, create)
	if got := costs(); got != "A=1 B=2 C=3" {
		t.Fatalf("create: %s", got)
	}
	apply(changes.ActionUpdate, variants("", `,"cost_price":20`, `,"cost_price":null`))
	if got := costs(); got != "A=1 B=20 C=null" {
		t.Fatalf("absent keeps, value replaces, null clears: %s", got)
	}
}
