//go:build integration

package presentation_test

import (
	"strings"
	"testing"

	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	attributeinfra "github.com/u-huey/elc-go/internal/attribute/infrastructure"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/platform/db"
	productapplication "github.com/u-huey/elc-go/internal/product/application"
	productdomain "github.com/u-huey/elc-go/internal/product/domain"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
)

const productTables = `(SELECT md5(string_agg(x::text, '' ORDER BY id)) FROM products x), (SELECT md5(string_agg(x::text, '' ORDER BY id)) FROM product_variants x),
	(SELECT md5(string_agg(x::text, '' ORDER BY id)) FROM product_attribute_values x),
	(SELECT md5(string_agg(x::text, '' ORDER BY id)) FROM product_options x), (SELECT md5(string_agg(x::text, '' ORDER BY id)) FROM product_variant_components x)`

func registerProduct(service *changesapplication.Service) {
	service.Register(productapplication.ProductEntity, productapplication.ProductChanges{
		Repo: func(q db.Querier) productdomain.ProductRepository {
			return productinfra.NewPostgresProductRepository(q)
		},
		Attributes: func(q db.Querier) attributedomain.AttributeDefinitionRepository {
			return attributeinfra.NewPostgresAttributeDefinitionRepository(q)
		},
	})
}

type seededProduct struct {
	desk
	id         string
	attributes map[string]string
}

func (d desk) seedProduct() seededProduct {
	d.t.Helper()
	d.seedCatalog()
	p := seededProduct{desk: d, attributes: map[string]string{}}
	for code, dataType := range map[string]string{"hp": "number", "gas": "text", "wifi": "boolean", "mau": "multiselect"} {
		p.attributes[code] = d.value(`INSERT INTO attribute_definitions (code, name, data_type, options, is_required)
			VALUES ($1 || '-' || $2::text, $2, $3, '{đỏ,xanh}', $2 = 'hp') RETURNING id::text`, d.slug, code, dataType)
	}
	d.exec(d.t, `INSERT INTO category_attribute_definitions (category_id, attribute_definition_id)
		SELECT c.id, a.id FROM categories c, attribute_definitions a WHERE c.slug = $1 || '-category' AND a.code LIKE $1 || '%'`, d.slug)
	d.exec(d.t, `INSERT INTO product_lines (brand_id, code, name, tier_rank) SELECT id, $1, 'Dòng', 1 FROM brands WHERE slug = $1 || '-brand'`, d.slug)
	p.id = d.value(`INSERT INTO products (name, slug, status, category_id, brand_id, product_line_id, name_align, highlights, topic_labels, is_featured, order_index,
			meta_title, meta_description, images, description)
		SELECT 'Máy gốc', $1, 'published', c.id, b.id, l.id, 'center', '{êm,bền}', '{chu-de:chon-mua}', true, 4, 'SEO', 'Mô tả',
			'[{"url":"https://ngoai.example.org/cu.webp","alt":"chữ cũ","cropVariants":{"1:1":"https://ngoai.example.org/cu-vuong.webp"}}]', $2
		FROM categories c, brands b, product_lines l WHERE c.slug = $1 || '-category' AND b.slug = $1 || '-brand' AND l.code = $1 RETURNING id::text`, d.slug, oldArticle)
	d.exec(d.t, `INSERT INTO product_attribute_values (product_id, attribute_definition_id, value_number, value_text, value_boolean)
		VALUES ($1, $2, 1.5, NULL, NULL), ($1, $3, NULL, 'R32', NULL), ($1, $4, NULL, NULL, false)`, p.id, p.attributes["hp"], p.attributes["gas"], p.attributes["wifi"])
	d.exec(d.t, `INSERT INTO product_variants (product_id, mpn, sku, is_default, is_standalone, original_price, sale_price, cost_price, is_active, order_index)
		VALUES ($1, $2 || '-BO', $2 || '-BO', true, true, 9500000, 9000000, 7654321, true, 0),
			($1, $2 || '-LANH', $2 || '-LANH', false, false, 0, NULL, 4000000, true, 1),
			($1, $2 || '-NONG', $2 || '-NONG', false, false, 0, NULL, 3000000, true, 2)`, p.id, d.slug)
	return p
}

func (d desk) dropProducts() {
	d.exec(d.t, "DELETE FROM products WHERE slug LIKE $1", d.slug+"%")
	d.exec(d.t, "DELETE FROM product_lines WHERE code LIKE $1", d.slug+"%")
}

func (p seededProduct) args(action string, extra map[string]any) map[string]any {
	return with(map[string]any{"type": "product", "action": action, "id": p.id, "expected_updated_at": p.readAt("products", p.id)}, extra)
}

func (p seededProduct) set(fields map[string]any) map[string]any {
	return p.args("update", map[string]any{"fields": fields})
}

func (p seededProduct) variants() string {
	return p.value("SELECT string_agg(x::text, E'\n' ORDER BY order_index) FROM product_variants x WHERE product_id = $1", p.id)
}

func (p seededProduct) specs() string {
	return p.value(`SELECT string_agg(concat_ws('=', a.name, v.value_number, v.value_text, v.value_boolean, NULLIF(v.value_options, '{}')::text), ' ' ORDER BY a.name)
		FROM product_attribute_values v JOIN attribute_definitions a ON a.id = v.attribute_definition_id WHERE v.product_id = $1`, p.id)
}

func (p seededProduct) spec(code string, extra map[string]any) map[string]any {
	return with(map[string]any{"attribute_definition_id": strings.ToUpper(p.attributes[code])}, extra)
}

func (p seededProduct) sentFields(proposed map[string]any) string {
	return p.value("SELECT string_agg(key, ',' ORDER BY key) FROM content_changes, jsonb_object_keys(payload) key WHERE id = $1", proposed["change_id"])
}

func TestSavingSpecsKeepsTheValueOfADeletedAttribute(t *testing.T) {
	d := startDesk(t)
	approver, user := d.hire("admin"), d.hire("user")
	p := d.seedProduct()
	d.exec(t, "UPDATE attribute_definitions SET deleted_at = now() WHERE id = $1", p.attributes["wifi"])
	d.fullRound(user, approver, p.set(map[string]any{"attribute_values": []any{p.spec("hp", map[string]any{"value_number": 2.5})}}))
	if got := p.specs(); got != "gas=R32 hp=2.5 wifi=f" {
		t.Errorf("specs = %s", got)
	}
	if got := p.value("SELECT facet_tokens::text FROM products WHERE id = $1", p.id); got != "{}" {
		t.Errorf("facet_tokens = %s", got)
	}
}

func TestProposeProductKeepsEveryOtherField(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	p := d.seedProduct()
	rest := func(changed ...string) string {
		return p.value("SELECT (to_jsonb(x) - $2::text[] - '{updated_at,deleted_at,search_vector}'::text[])::text FROM products x WHERE id = $1", p.id, append([]string{}, changed...))
	}
	variants, specs := p.variants(), p.specs()
	round := func(who author, args map[string]any, changed ...string) map[string]any {
		t.Helper()
		before := rest(changed...)
		proposed := d.fullRound(who, approver, args)
		if rest(changed...) != before {
			t.Errorf("lost fields:\nwas %s\nnow %s", before, rest(changed...))
		}
		if p.variants() != variants {
			t.Errorf("variants rewritten:\nwas %s\nnow %s", variants, p.variants())
		}
		return proposed
	}

	proposed := round(user, p.args("update", map[string]any{"fields": map[string]any{"name": "Máy mới"}, "body_edits": block("delete", 0, "")}), "name", "description")
	if got := asJSON(proposed["changed"]); got != `["body","name"]` {
		t.Errorf("changed = %s", got)
	}
	if got := p.sentFields(proposed); strings.Contains(got, "variants") || strings.Contains(got, "options") || strings.Contains(got, "attribute_values") {
		t.Errorf("payload = %s", got)
	}
	if got := p.value("SELECT name || description::text FROM products WHERE id = $1", p.id); !strings.HasPrefix(got, "Máy mới") ||
		strings.Contains(got, "Bỏ qua") || !strings.Contains(got, "Đoạn hai") || !strings.Contains(got, "video") {
		t.Errorf("row = %s", got)
	}

	round(user, p.set(map[string]any{"images": []any{map[string]any{"url": ownImage}, map[string]any{"url": "https://ngoai.example.org/cu.webp", "caption": "mới"}}}), "images")
	if got := p.value("SELECT images::text FROM products WHERE id = $1", p.id); !strings.Contains(got, "cu-vuong.webp") || !strings.Contains(got, "chữ cũ") || !strings.Contains(got, ownImage) {
		t.Errorf("images = %s", got)
	}
	if p.specs() != specs {
		t.Errorf("specs = %s, want %s", p.specs(), specs)
	}

	round(user, p.set(map[string]any{"attribute_values": []any{p.spec("hp", map[string]any{"value_number": 2.5}),
		p.spec("gas", map[string]any{"remove": true}), p.spec("mau", map[string]any{"value_options": []any{"xanh"}})}}), "facet_tokens")
	if got := p.specs(); got != "hp=2.5 mau={xanh} wifi=f" {
		t.Errorf("specs = %s", got)
	}

	round(user, p.set(map[string]any{"product_line_id": ""}), "product_line_id")
	if got := p.value("SELECT (product_line_id IS NULL)::text FROM products WHERE id = $1", p.id); got != "true" {
		t.Errorf("product line still set")
	}

	open := d.propose(user, p.set(map[string]any{"attribute_values": []any{p.spec("wifi", map[string]any{"value_boolean": true})}}))
	edited := round(user, with(p.set(map[string]any{"highlights": []any{"mát"}}), editing(open, nil)), "highlights", "facet_tokens")
	if got := asJSON(edited["changed"]); got != `["attribute_values","highlights"]` || p.specs() != "hp=2.5 mau={xanh} wifi=t" {
		t.Errorf("edited = %s %s", got, p.specs())
	}

	d.refuse(user, "propose", "FORBIDDEN", p.args("delete", nil))
	round(writer, p.args("delete", nil))
	round(user, p.args("restore", nil))
}

func TestProposeProductRefusals(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	p := d.seedProduct()
	value := func(items ...any) map[string]any { return p.set(map[string]any{"attribute_values": items}) }
	two := map[string]any{"value_number": 2}
	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"cost_price":          {"VALIDATION_ERROR", p.set(map[string]any{"cost_price": 1})},
		"description":         {"VALIDATION_ERROR", p.set(map[string]any{"description": map[string]any{"type": "doc"}})},
		"status":              {"VALIDATION_ERROR", p.set(map[string]any{"status": "archived"})},
		"crops":               {"VALIDATION_ERROR", p.set(map[string]any{"images": []any{map[string]any{"url": ownImage, "cropVariants": map[string]any{}}}})},
		"foreign image":       {"VALIDATION_ERROR", p.set(map[string]any{"images": []any{map[string]any{"url": "https://ngoai.example.org/la.webp"}}})},
		"no category":         {"VALIDATION_ERROR", p.set(map[string]any{"category_id": ""})},
		"derived label":       {"VALIDATION_ERROR", p.set(map[string]any{"topic_labels": []any{"hang:" + d.slug + "-brand"}})},
		"unknown line":        {"CONFLICT", p.set(map[string]any{"product_line_id": "00000000-0000-4000-8000-000000000000"})},
		"same specs":          {"NO_CHANGE", value(p.spec("hp", map[string]any{"value_number": 1.5}))},
		"same spec twice":     {"VALIDATION_ERROR", value(p.spec("hp", two), p.spec("hp", two))},
		"two values":          {"VALIDATION_ERROR", value(p.spec("hp", with(two, map[string]any{"value_text": "x"})))},
		"no value":            {"VALIDATION_ERROR", value(p.spec("hp", nil))},
		"blank value":         {"VALIDATION_ERROR", value(p.spec("gas", map[string]any{"value_text": ""}))},
		"wrong value type":    {"VALIDATION_ERROR", value(p.spec("hp", map[string]any{"value_text": "hai"}))},
		"remove with value":   {"VALIDATION_ERROR", value(p.spec("gas", map[string]any{"remove": true, "value_text": "x"}))},
		"remove missing spec": {"VALIDATION_ERROR", value(p.spec("mau", map[string]any{"remove": true}))},
		"remove required":     {"VALIDATION_ERROR", value(p.spec("hp", map[string]any{"remove": true}))},
		"no spec id":          {"VALIDATION_ERROR", value(two)},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}
}

func TestChangesNeverShowsCropsOrCost(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("user")
	p := d.seedProduct()
	open := d.propose(writer, p.set(map[string]any{"images": []any{map[string]any{"url": "https://ngoai.example.org/cu.webp", "alt": "khác"}}}))
	result, err := callWrite(writer.session, "changes", map[string]any{"id": open["change_id"]})
	if err != nil || result.IsError {
		t.Fatalf("%v %s", err, textOf(result))
	}
	if out := asJSON(result.StructuredContent); strings.Contains(out, "crop") || strings.Contains(out, "vuong") || strings.Contains(out, "cost") || !strings.Contains(out, "khác") {
		t.Errorf("changes = %s", out)
	}
}
