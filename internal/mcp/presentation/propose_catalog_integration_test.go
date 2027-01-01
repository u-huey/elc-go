//go:build integration

package presentation_test

import (
	"strings"
	"testing"
)

var catalogTables = map[string]string{"brand": "brands", "category": "categories", "group": "group_categories"}

func (d desk) seedCatalog() (ids map[string]string) {
	d.t.Helper()
	d.exec(d.t, `INSERT INTO group_categories (name, slug, image_url, is_featured, is_hidden, order_index, meta_title, meta_description, content)
		VALUES ('Gốc ' || $1, $1 || '-group', 'https://ngoai.example.org/cu.webp', true, true, 4, 'SEO', 'Mô tả', $2)`, d.slug, oldArticle)
	d.exec(d.t, `INSERT INTO categories (name, slug, group_id, image_url, is_featured, is_hidden, order_index, meta_title, meta_description, content)
		SELECT name, $1 || '-category', id, image_url, true, true, 4, 'SEO', 'Mô tả', content FROM group_categories WHERE slug = $1 || '-group'`, d.slug)
	d.exec(d.t, `INSERT INTO brands (name, slug, logo_url, is_featured, order_index, meta_title, meta_description, warranty_policy, content)
		VALUES ('Gốc ' || $1, $1 || '-brand', 'https://ngoai.example.org/cu.webp', true, 4, 'SEO', 'Mô tả', 'Bảo hành', $2)`, d.slug, oldArticle)
	ids = map[string]string{}
	for contentType, table := range catalogTables {
		ids[contentType] = d.value("SELECT id::text FROM "+table+" WHERE slug = $1", d.slug+"-"+contentType)
	}
	return ids
}

func TestProposeCatalogKeepsEveryOtherField(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	ids := d.seedCatalog()
	for _, contentType := range []string{"brand", "category", "group"} {
		table := catalogTables[contentType]
		t.Run(contentType, func(t *testing.T) {
			d := d
			d.t = t
			id, newSlug := ids[contentType], d.slug+"-tao-"+contentType
			rest := func() string {
				return d.value("SELECT (to_jsonb(x) - 'name' - 'content' - 'updated_at' - 'deleted_at')::text FROM "+table+" x WHERE id = $1", id)
			}
			before := rest()
			args := func(action string, extra map[string]any) map[string]any {
				return with(map[string]any{"type": contentType, "action": action, "id": id, "expected_updated_at": d.readAt(table, id)}, extra)
			}
			rename := map[string]any{"fields": map[string]any{"name": "Mới " + d.slug}, "body_edits": block("delete", 0, "")}
			if got := asJSON(d.fullRound(user, approver, args("update", rename))["changed"]); got != `["body","name"]` {
				t.Errorf("changed = %s", got)
			}
			if rest() != before {
				t.Errorf("lost fields:\nwas %s\nnow %s", before, rest())
			}
			if got := d.value("SELECT name || content::text FROM "+table+" WHERE id = $1", id); !strings.HasPrefix(got, "Mới ") ||
				strings.Contains(got, "Bỏ qua") || !strings.Contains(got, "Đoạn hai") || !strings.Contains(got, "video") {
				t.Errorf("row = %s", got)
			}

			d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
			d.fullRound(writer, approver, args("delete", nil))
			d.fullRound(user, approver, args("restore", nil))

			create := map[string]any{"type": contentType, "action": "create"}
			open := d.propose(user, with(create, map[string]any{"fields": map[string]any{"name": "Tạo " + d.slug, "slug": newSlug}}))
			d.fullRound(user, approver, with(create, editing(open, map[string]any{"body_edits": block("insert_after", -1, "Thân")})))
			if got := d.value("SELECT concat_ws('|', name, deleted_at IS NULL, content::text) FROM "+table+" WHERE slug = $1", newSlug); !strings.HasPrefix(got, "Tạo "+d.slug+"|t|") || !strings.Contains(got, "Thân") {
				t.Errorf("created = %s", got)
			}
		})
	}
}

func TestProposeCatalogRefusals(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	ids := d.seedCatalog()
	update := func(contentType string, fields map[string]any) map[string]any {
		id := ids[contentType]
		return map[string]any{"type": contentType, "action": "update", "id": id, "expected_updated_at": d.readAt(catalogTables[contentType], id), "fields": fields}
	}
	foreign := "https://ngoai.example.org/la.webp"
	create := func(contentType string, extra map[string]any) map[string]any {
		return map[string]any{"type": contentType, "action": "create", "fields": with(map[string]any{"name": "Khác " + d.slug, "slug": d.slug + "-khac"}, extra)}
	}
	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"foreign logo":      {"VALIDATION_ERROR", update("brand", map[string]any{"logo_url": foreign})},
		"foreign cover":     {"VALIDATION_ERROR", create("category", map[string]any{"image_url": foreign})},
		"old logo, no edit": {"NO_CHANGE", update("brand", map[string]any{"logo_url": "https://ngoai.example.org/cu.webp"})},
		"unknown group":     {"CONFLICT", create("category", map[string]any{"group_id": "00000000-0000-4000-8000-000000000000"})},
		"children":          {"VALIDATION_ERROR", update("group", map[string]any{"categories": []any{}})},
		"content":           {"VALIDATION_ERROR", update("group", map[string]any{"content": map[string]any{}})},
		"taken brand slug":  {"CONFLICT", create("brand", map[string]any{"slug": d.slug + "-brand"})},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}
	d.propose(writer, create("brand", nil))
	d.refuse(writer, "propose", "OPEN_EXISTS", create("brand", map[string]any{"name": "Khác nữa"}))

	for _, contentType := range []string{"category", "group"} {
		id := ids[contentType]
		d.exec(t, "UPDATE "+catalogTables[contentType]+" SET deleted_at = now() WHERE id = $1", id)
		if text := d.refuse(writer, "propose", "VALIDATION_ERROR", create(contentType, map[string]any{"slug": d.slug + "-" + contentType})); !strings.Contains(text, id) || !strings.Contains(text, "restore") {
			t.Errorf("%s: %s", contentType, text)
		}
	}
}

func TestCategoryLeavesItsGroupAndDeletingAGroupTakesItsCategories(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	ids := d.seedCatalog()
	category, group := ids["category"], ids["group"]
	move := func(groupID string) {
		t.Helper()
		d.fullRound(writer, approver, map[string]any{"type": "category", "action": "update", "id": category,
			"expected_updated_at": d.readAt("categories", category), "fields": map[string]any{"group_id": groupID}})
		if got := d.value("SELECT COALESCE(group_id::text, '') FROM categories WHERE id = $1", category); got != groupID {
			t.Errorf("group_id = %q, want %q", got, groupID)
		}
	}
	move("")
	move(group)
	d.fullRound(writer, approver, map[string]any{"type": "group", "action": "delete", "id": group, "expected_updated_at": d.readAt("group_categories", group)})
	if got := d.value("SELECT (deleted_at IS NOT NULL)::text FROM categories WHERE id = $1", category); got != "true" {
		t.Errorf("category deleted = %s", got)
	}
}
