//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
	productapplication "github.com/u-huey/elc-go/internal/product/application"
	productdomain "github.com/u-huey/elc-go/internal/product/domain"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
)

func TestMergeCatalogPageSendsTheWholeCurrentVersion(t *testing.T) {
	p := newContentPool(t)
	id := productapplication.CatalogPageID
	reset := "UPDATE product_catalog_page SET content = NULL, meta_title = NULL, meta_description = NULL"
	t.Cleanup(func() { _, _ = p.conn.Exec(context.Background(), reset) })
	row := func() string {
		return p.scalar("SELECT concat_ws('|', COALESCE(content::text, '-'), COALESCE(meta_title, '-'), COALESCE(meta_description, '-')) FROM product_catalog_page")
	}

	if _, err := p.conn.Exec(context.Background(), reset); err != nil {
		t.Fatal(err)
	}
	p.apply("catalog_page", changes.ActionUpdate, id, p.merge("catalog_page", id, `{"meta_title":"a"}`))
	if want := "-|a|-"; row() != want {
		t.Errorf("empty columns must stay empty: want %q got %q", want, row())
	}

	p.apply("catalog_page", changes.ActionUpdate, id, `{"content":{"type":"doc"},"meta_description":"b"}`)
	payload := p.merge("catalog_page", id, `{"meta_title":"c"}`)
	wantFields(t, payload, "content", "meta_title", "meta_description")
	p.apply("catalog_page", changes.ActionUpdate, id, payload)
	if want := `{"type": "doc"}|c|b`; row() != want {
		t.Errorf("want %q got %q", want, row())
	}
}

func TestMergeProductLineSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(productapplication.ProductLineEntity, productapplication.ProductLineChanges{Repo: func(q db.Querier) productdomain.ProductLineRepository {
		return productinfra.NewPostgresProductLineRepository(q)
	}})
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM product_lines WHERE code LIKE $1", p.slug+"%")
	})
	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	open := p.send("product_line", changes.ActionCreate, "", fmt.Sprintf(
		`{"brand_id":"%s","category_id":"%s","code":"%s","name":"Nháp","tier_rank":2,"description":"tả","mpn_prefixes":["FT","RK"]}`, brand, category, p.slug))
	merged, err := p.svc.Merge("product_line", changes.ActionCreate, open.Payload, json.RawMessage(`{"name":"Dòng"}`))
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, string(merged), "brand_id", "category_id", "code", "name", "tier_rank", "description", "mpn_prefixes")
	id := p.apply("product_line", changes.ActionCreate, "", string(merged)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, brand_id, COALESCE(category_id::text, '-'), code, tier_rank, COALESCE(description, '-'), mpn_prefixes::text)
			FROM product_lines WHERE id = $1`, id)
	}
	before := row()
	if !strings.HasPrefix(before, "Dòng|") {
		t.Fatalf("create: %q", before)
	}

	payload := p.merge("product_line", id, `{"name":"Mới"}`)
	wantFields(t, payload, "category_id", "name", "tier_rank", "description", "mpn_prefixes")
	p.apply("product_line", changes.ActionUpdate, id, payload)
	if want := "Mới" + strings.TrimPrefix(before, "Dòng"); row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}

	p.apply("product_line", changes.ActionUpdate, id, p.merge("product_line", id, `{"category_id":null,"mpn_prefixes":[]}`))
	if want := "Mới|" + brand + "|-|" + p.slug + "|2|tả|{}"; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
	if _, err := p.mergeCurrent("product_line", id, `{"tier_rank":"cao"}`); code(err) != "VALIDATION_ERROR" {
		t.Errorf("wrong type: %v", err)
	}
}
