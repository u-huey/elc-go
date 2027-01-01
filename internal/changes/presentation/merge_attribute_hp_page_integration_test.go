//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	hppagepresentation "github.com/u-huey/elc-go/internal/hp-page/presentation"
)

func TestMergeAttributeSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	id := p.apply("attribute_definition", changes.ActionCreate, "", fmt.Sprintf(
		`{"code":"%s","name":"Kiểu","group_label":"Chung","data_type":"select","unit":"dB","options":["a","b"],"order_index":3,"is_required":true,"category_ids":["%s"]}`,
		p.slug, category)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, code, group_label, data_type, unit, options::text, order_index, is_required,
			(SELECT string_agg(category_id::text, ',') FROM category_attribute_definitions WHERE attribute_definition_id = d.id))
			FROM attribute_definitions d WHERE id = $1`, id)
	}
	before := row()

	payload := p.merge("attribute_definition", id, `{"name":"Mới","unit":null}`)
	wantFields(t, payload, "name", "group_label", "unit", "options", "order_index", "is_required", "category_ids")
	p.apply("attribute_definition", changes.ActionUpdate, id, payload)
	if want := "Mới" + strings.TrimPrefix(before, "Kiểu"); row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}
}

func TestMergeHpPageSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(hppagepresentation.HpPageEntity, hppagepresentation.HpPageChanges{Repo: hppagepresentation.NewHpPageStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM hp_pages WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/san-pham/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	row := func(id string) string {
		return p.scalar(`SELECT concat_ws('|', name, slug, image_url, COALESCE(content::text, '-'), COALESCE(attribute_code, '-'), COALESCE(attribute_values::text, '-'),
			COALESCE(category_ids::text, '-'), COALESCE(brand_ids::text, '-'), COALESCE(meta_title, '-'), COALESCE(meta_description, '-'), order_index) FROM hp_pages WHERE id = $1`, id)
	}

	full := p.apply("hp_page", changes.ActionCreate, "", fmt.Sprintf(`{"name":"1 HP","slug":"%s","image_url":"a.webp","content":{"type":"doc"},
		"attribute_code":"phan_khuc_hp","attribute_values":["1 HP"],"category_ids":["%s"],"brand_ids":["%s"],"meta_title":"seo","meta_description":"mô tả","order_index":2}`,
		p.slug, category, brand)).EntityID
	before := row(full)
	payload := p.merge("hp_page", full, `{"name":"Mới"}`)
	wantFields(t, payload, "name", "slug", "image_url", "content", "attribute_code", "attribute_values", "category_ids", "brand_ids",
		"meta_title", "meta_description", "order_index")
	p.apply("hp_page", changes.ActionUpdate, full, payload)
	if want := "Mới" + strings.TrimPrefix(before, "1 HP"); row(full) != want {
		t.Errorf("want %q\ngot  %q", want, row(full))
	}

	bare := p.apply("hp_page", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Trống","slug":"%s-trong","attribute_values":[],"category_ids":[],"brand_ids":["%s"]}`, p.slug, brand)).EntityID
	before = row(bare)
	p.apply("hp_page", changes.ActionUpdate, bare, p.merge("hp_page", bare, `{"name":"Mới"}`))
	if want := "Mới" + strings.TrimPrefix(before, "Trống"); row(bare) != want {
		t.Errorf("empty columns must stay empty:\nwant %q\ngot  %q", want, row(bare))
	}
}
