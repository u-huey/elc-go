//go:build integration

package presentation_test

import (
	"strings"
	"testing"
)

func TestProposeRefusesBadSlugsOnlyWhenTheyChange(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	product := d.seedProduct()
	ids := map[string]string{
		"product": product.id,
		"project": d.seedProject("-du-an"),
		"hp_page": d.value(`INSERT INTO hp_pages (name, slug, brand_ids) SELECT 'Công suất', $1 || '-hp', ARRAY[id] FROM brands WHERE slug = $1 || '-brand' RETURNING id::text`, d.slug),
	}
	ids["project_type"] = d.value("SELECT id::text FROM project_type WHERE slug = $1 || '-loai'", d.slug)
	tables := map[string]string{"product": "products", "project": "projects", "hp_page": "hp_pages", "project_type": "project_type"}
	for contentType, table := range catalogTables {
		ids[contentType], tables[contentType] = d.value("SELECT id::text FROM "+table+" WHERE slug = $1", d.slug+"-"+contentType), table
	}
	for contentType, table := range tables {
		t.Run(contentType, func(t *testing.T) {
			d := d
			d.t = t
			id := ids[contentType]
			update := func(fields map[string]any) map[string]any {
				return map[string]any{"type": contentType, "action": "update", "id": id, "expected_updated_at": d.readAt(table, id), "fields": fields}
			}
			for _, slug := range []string{"Sai Slug x!", d.slug + "-Hoa", "", strings.Repeat("a", 201)} {
				d.refuse(writer, "propose", "VALIDATION_ERROR", update(map[string]any{"slug": slug}))
			}
			d.exec(t, "UPDATE "+table+" SET slug = $2 WHERE id = $1", id, d.slug+"_Cu_"+contentType)
			name := "name"
			if contentType == "project" {
				name = "title"
			}
			d.propose(writer, update(map[string]any{name: "Đổi " + d.slug}))
		})
	}
	for _, contentType := range []string{"brand", "category", "group", "project_type"} {
		d.refuse(writer, "propose", "VALIDATION_ERROR", map[string]any{"type": contentType, "action": "create",
			"fields": map[string]any{"name": "Mới " + d.slug, "slug": "Sai Slug x!"}})
	}
}

func TestProposeRefusesNewLinksToDeletedItems(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	product := d.seedProduct()
	category := d.value("SELECT id::text FROM categories WHERE slug = $1 || '-category'", d.slug)
	gone := d.value("INSERT INTO categories (name, slug, deleted_at) VALUES ('Đã xoá', $1 || '-gone', now()) RETURNING id::text", d.slug)
	goneBrand := d.value("INSERT INTO brands (name, slug, deleted_at) VALUES ('Đã xoá ' || $1, $1 || '-gone', now()) RETURNING id::text", d.slug)

	for field, id := range map[string]string{"category_id": gone, "brand_id": goneBrand} {
		if text := d.refuse(writer, "propose", "VALIDATION_ERROR", product.set(map[string]any{field: id})); !strings.Contains(text, id) {
			t.Errorf("%s: %s", field, text)
		}
	}

	attribute := product.attributes["gas"]
	projectType := d.value("INSERT INTO project_type (name, slug) VALUES ('Loại', $1 || '-loai') RETURNING id::text", d.slug)
	owners := map[string]struct{ id, table, link string }{
		"attribute":    {attribute, "attribute_definitions", "INSERT INTO category_attribute_definitions (attribute_definition_id, category_id) VALUES ($1, $2)"},
		"project_type": {projectType, "project_type", "INSERT INTO project_type_category (project_type_id, category_id) VALUES ($1, $2)"},
	}
	for contentType, owner := range owners {
		t.Run(contentType, func(t *testing.T) {
			d := d
			d.t = t
			update := func(fields map[string]any) map[string]any {
				return map[string]any{"type": contentType, "action": "update", "id": owner.id, "expected_updated_at": d.readAt(owner.table, owner.id), "fields": fields}
			}
			d.refuse(writer, "propose", "VALIDATION_ERROR", update(map[string]any{"category_ids": []any{gone}}))
			d.exec(t, owner.link, owner.id, gone)
			kept := []any{gone}
			if contentType == "project_type" {
				kept = append(kept, category)
			}
			d.propose(writer, update(map[string]any{"name": "Đổi " + d.slug, "category_ids": kept}))
		})
	}
	d.refuse(writer, "propose", "VALIDATION_ERROR", map[string]any{"type": "project_type", "action": "create",
		"fields": map[string]any{"name": "Mới " + d.slug, "slug": d.slug + "-moi", "category_ids": []any{gone}}})

	d.exec(t, "UPDATE categories SET deleted_at = now() WHERE id = $1", category)
	d.exec(t, "UPDATE brands SET deleted_at = now() WHERE slug = $1 || '-brand'", d.slug)
	brand := d.value("SELECT brand_id::text FROM products WHERE id = $1", product.id)
	d.propose(writer, product.set(map[string]any{"name": "Đổi " + d.slug, "category_id": category, "brand_id": brand}))
}
