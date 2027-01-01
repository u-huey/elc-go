//go:build integration

package presentation_test

import (
	"fmt"
	"strings"
	"testing"
)

func TestProposePageAndServiceKeepEveryOtherField(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	category := d.value("SELECT id::text FROM categories WHERE slug = 'seed-danh-muc'")
	d.exec(t, `INSERT INTO pages (title, slug, short_title, title_align, is_published, meta_title, meta_description, order_index, content)
		VALUES ('Gốc', $1, 'Ngắn', 'right', true, 'SEO', 'Mô tả', 4, $2)`, d.slug, oldArticle)
	d.exec(t, `INSERT INTO services (title, slug, short_title, title_align, is_published, meta_title, meta_description, order_index, content,
			description, line, labels, brief_prompts, brief_fields, topic_labels, images)
		VALUES ('Gốc', $1, 'Ngắn', 'right', true, 'SEO', 'Mô tả', 4, $2, 'Tả', 'thi-cong', '{nhãn}', '{Diện tích?}',
			'[{"key":"so_phong","label":"Số phòng","kind":"number","unit":"phòng"}]', '{chu-de:chon-mua}', '[{"url":"https://ngoai.example.org/cu.webp","alt":"cũ"}]')`,
		d.slug, oldArticle)
	d.exec(t, "INSERT INTO service_categories (service_id, category_id) SELECT id, $2 FROM services WHERE slug = $1", d.slug, category)

	for contentType, table := range map[string]string{"page": "pages", "service": "services"} {
		t.Run(contentType, func(t *testing.T) {
			d := d
			d.t = t
			id := d.value("SELECT id::text FROM "+table+" WHERE slug = $1", d.slug)
			rest := func() string {
				return d.value("SELECT (to_jsonb(x) - 'title' - 'content' - 'updated_at' - 'deleted_at')::text || (SELECT count(*) FROM service_categories WHERE service_id = x.id) FROM "+table+" x WHERE id = $1", id)
			}
			before := rest()
			args := func(action string) map[string]any {
				return map[string]any{"type": contentType, "action": action, "id": id, "expected_updated_at": d.readAt(table, id)}
			}
			update := args("update")
			update["fields"] = map[string]any{"title": "Mới"}
			update["body_edits"] = []any{map[string]any{"op": "delete", "index": 0}}
			if got := asJSON(d.fullRound(writer, approver, update)["changed"]); got != `["body","title"]` {
				t.Errorf("changed = %s", got)
			}
			if rest() != before {
				t.Errorf("lost fields:\nwas %s\nnow %s", before, rest())
			}
			if got := d.value("SELECT title || content::text FROM "+table+" WHERE id = $1", id); !strings.HasPrefix(got, "Mới{") ||
				strings.Contains(got, "Bỏ qua") || !strings.Contains(got, "Đoạn hai") || !strings.Contains(got, "video") {
				t.Errorf("row = %s", got)
			}
			d.refuse(d.hire("user"), "propose", "FORBIDDEN", args("delete"))
			d.fullRound(writer, approver, args("delete"))
			d.fullRound(writer, approver, args("restore"))
			d.fullRound(writer, approver, map[string]any{"type": contentType, "action": "create", "body": "Thân",
				"fields": map[string]any{"title": "Tạo", "slug": d.slug + "-tao"}})
			if got := d.value("SELECT concat_ws('|', title, is_published) FROM "+table+" WHERE slug = $1", d.slug+"-tao"); got != "Tạo|f" {
				t.Errorf("created = %s", got)
			}
		})
	}
	service := d.value("SELECT id::text FROM services WHERE slug = $1", d.slug)
	for name, fields := range map[string]map[string]any{
		"foreign image": {"images": []any{map[string]any{"url": "https://ngoai.example.org/la.webp"}}},
		"unknown line":  {"line": "khac"},
		"bad brief":     {"brief_fields": []any{map[string]any{"label": "A", "kind": "khac"}}},
		"brief extra":   {"brief_fields": []any{map[string]any{"label": "A", "cost_price": "1"}}},
	} {
		if text := d.refuse(writer, "propose", "VALIDATION_ERROR", map[string]any{"type": "service", "action": "update", "id": service,
			"expected_updated_at": d.readAt("services", service), "fields": fields}); text == "" {
			t.Error(name)
		}
	}
}

func TestProposeFAQ(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	owner, _ := d.news("")
	deleted, _ := d.news("-xoa")
	d.exec(t, "UPDATE news SET deleted_at = now() WHERE id = $1", deleted)
	create := func(ownerType, ownerID, question string) map[string]any {
		return map[string]any{"type": "faq", "action": "create", "fields": map[string]any{
			"owner_type": ownerType, "owner_id": ownerID, "question": question, "answer": "Đáp", "is_published": true}}
	}
	first, _ := d.fullRound(writer, approver, create("news", owner, "Một?"))["entity_id"].(string)
	second, _ := d.fullRound(writer, approver, create("news", owner, "Hai?"))["entity_id"].(string)
	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"deleted owner":      {"NOT_FOUND", create("news", deleted, "Ba?")},
		"owner of other":     {"NOT_FOUND", create("page", owner, "Ba?")},
		"type without faq":   {"VALIDATION_ERROR", create("lead", owner, "Ba?")},
		"empty question":     {"VALIDATION_ERROR", create("news", owner, " ")},
		"restore":            {"VALIDATION_ERROR", map[string]any{"type": "faq", "action": "restore", "id": first, "expected_updated_at": d.readAt("faqs", first)}},
		"body":               {"VALIDATION_ERROR", map[string]any{"type": "faq", "action": "update", "id": first, "expected_updated_at": d.readAt("faqs", first), "body_edits": []any{map[string]any{"op": "delete", "index": 0}}}},
		"delete no confirm":  {"VALIDATION_ERROR", map[string]any{"type": "faq", "action": "delete", "id": first, "expected_updated_at": d.readAt("faqs", first)}},
		"delete other names": {"VALIDATION_ERROR", map[string]any{"type": "faq", "action": "delete", "id": first, "expected_updated_at": d.readAt("faqs", first), "confirm_name": "Hai?"}},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}

	d.fullRound(writer, approver, map[string]any{"type": "faq", "action": "update", "id": first,
		"expected_updated_at": d.readAt("faqs", first), "fields": map[string]any{"answer": "Đáp mới"}})
	if got := d.value("SELECT concat_ws('|', owner_type, question, answer, is_published) FROM faqs WHERE id = $1", first); got != "news|Một?|Đáp mới|t" {
		t.Errorf("updated = %s", got)
	}

	shown := strings.Split(d.value("SELECT string_agg(id::text, ',' ORDER BY order_index, created_at, id) FROM faqs WHERE owner_id = $1", owner), ",")
	swapped := []string{shown[1], shown[0]}
	reorder := func(expected, ids []string) map[string]any {
		return map[string]any{"type": "faq", "action": "reorder", "id": owner, "fields": map[string]any{"owner_type": "news", "ids": ids, "expected_ids": expected}}
	}
	d.refuse(writer, "propose", "BASE_CHANGED", reorder(swapped, shown[:1]))
	d.refuse(writer, "propose", "NO_CHANGE", reorder(shown, shown))
	d.refuse(writer, "propose", "VALIDATION_ERROR", reorder(shown, swapped[:1]))
	upper := func(ids []string) []string { return strings.Split(strings.ToUpper(strings.Join(ids, ",")), ",") }
	shouted := reorder(upper(shown), upper(swapped))
	shouted["id"] = strings.ToUpper(owner)
	d.fullRound(writer, approver, shouted)
	if got := d.value("SELECT string_agg(id::text, ',' ORDER BY order_index) FROM faqs WHERE owner_id = $1", owner); got != strings.Join(swapped, ",") {
		t.Errorf("order = %s, want %v", got, swapped)
	}

	d.fullRound(writer, approver, map[string]any{"type": "faq", "action": "delete", "id": second,
		"expected_updated_at": d.readAt("faqs", second), "confirm_name": " Hai? "})
	if got := d.value("SELECT count(*)::text FROM faqs WHERE id = $1", second); got != "0" {
		t.Errorf("FAQ still there: %s", fmt.Sprint(got))
	}
}
