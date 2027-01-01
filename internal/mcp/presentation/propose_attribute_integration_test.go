//go:build integration

package presentation_test

import (
	"slices"
	"strings"
	"testing"
)

func TestProposeAttributeAndItsCategories(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	d.seedCatalog()
	d.exec(t, "INSERT INTO categories (name, slug) VALUES ('Hai', $1)", d.slug+"-hai")
	categories := strings.Split(d.value("SELECT string_agg(id::text, ',' ORDER BY id) FROM categories WHERE slug LIKE $1", d.slug+"%"), ",")
	reversed := []string{strings.ToUpper(categories[1]), categories[0], categories[1]}

	create := map[string]any{"type": "attribute", "action": "create", "fields": map[string]any{"code": d.slug, "data_type": "select", "name": "Kiểu",
		"group_label": "Chung", "unit": "dB", "options": []any{"b", "a"}, "order_index": 3, "is_required": true, "category_ids": reversed}}
	open := d.propose(user, create)
	d.refuse(user, "propose", "OPEN_EXISTS", create)
	id, _ := d.fullRound(user, approver, map[string]any{"type": "attribute", "action": "create", "change_id": open["change_id"], "version": open["version"],
		"fields": map[string]any{"unit": ""}})["entity_id"].(string)
	row := func() string {
		return d.value(`SELECT concat_ws('|', name, code, data_type, group_label, unit, options::text, order_index, is_required, deleted_at IS NULL,
			(SELECT string_agg(category_id::text, ',' ORDER BY category_id) FROM category_attribute_definitions WHERE attribute_definition_id = x.id))
			FROM attribute_definitions x WHERE id = $1`, id)
	}
	rest := "|" + d.slug + "|select|Chung||{b,a}|3|t|t|"
	if want := "Kiểu" + rest + strings.Join(categories, ","); row() != want {
		t.Fatalf("created = %s\nwant      %s", row(), want)
	}

	args := func(action string, fields map[string]any) map[string]any {
		out := map[string]any{"type": "attribute", "action": action, "id": id, "expected_updated_at": d.readAt("attribute_definitions", id)}
		if fields != nil {
			out["fields"] = fields
		}
		return out
	}
	d.refuse(user, "propose", "NO_CHANGE", args("update", map[string]any{"category_ids": reversed}))
	if got := asJSON(d.fullRound(user, approver, args("update", map[string]any{"name": "Mới"}))["changed"]); got != `["name"]` {
		t.Errorf("changed = %s", got)
	}
	if want := "Mới" + rest + strings.Join(categories, ","); row() != want {
		t.Errorf("updated = %s\nwant      %s", row(), want)
	}
	for _, attached := range [][]string{categories[:1], {}, categories} {
		d.fullRound(user, approver, args("update", map[string]any{"category_ids": attached}))
		if want := strings.TrimSuffix("Mới"+rest+strings.Join(attached, ","), map[bool]string{true: "|"}[len(attached) == 0]); row() != want {
			t.Errorf("attached = %s\nwant       %s", row(), want)
		}
	}

	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"unknown category": {"VALIDATION_ERROR", args("update", map[string]any{"category_ids": slices.Concat(categories, []string{"00000000-0000-4000-8000-000000000000"})})},
		"change code":      {"VALIDATION_ERROR", args("update", map[string]any{"code": "khac"})},
		"change data_type": {"VALIDATION_ERROR", args("update", map[string]any{"data_type": "text"})},
		"bad data_type":    {"VALIDATION_ERROR", with(create, map[string]any{"fields": map[string]any{"code": d.slug + "-x", "name": "X", "data_type": "khac"}})},
		"taken code":       {"CONFLICT", create},
		"body":             {"VALIDATION_ERROR", with(args("update", nil), map[string]any{"body_edits": block("delete", 0, "")})},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}

	before := row()
	d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
	d.fullRound(writer, approver, args("delete", nil))
	d.fullRound(user, approver, args("restore", nil))
	if row() != before {
		t.Errorf("restored = %s\nwant       %s", row(), before)
	}
}
