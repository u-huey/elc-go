//go:build integration

package presentation_test

import (
	"fmt"
	"strings"
	"testing"

	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

const clientColumns = "client_name, client_kind, client_consent_at, client_consent_note, testimonial_quote, testimonial_author"

func (d desk) seedProject(suffix string) (id string) {
	d.t.Helper()
	d.exec(d.t, `INSERT INTO project_type (name, slug) VALUES ('Loại', $1) ON CONFLICT DO NOTHING`, d.slug+"-loai")
	return d.value(`INSERT INTO projects (title, slug, short_title, title_align, images, is_featured, meta_title, meta_description, order_index, description, topic_labels,
			project_type_id, location, completed_at, completed_precision, province, ward, indoor_units, capacity_hp, floors, brands,
			client_name, client_kind, client_consent_at, client_consent_note, testimonial_quote, testimonial_author)
		SELECT 'Gốc', $1, 'Ngắn', 'left', '[{"url":"https://ngoai.example.org/cu.webp","alt":"cũ","role":"before"}]', true, 'SEO', 'Mô tả', 4, $2, '{chu-de:chon-mua}',
			id, 'Quận 1', '2026-01-02', 'day', 'HCM', 'Gò Vấp', 4, 2.5, 2, '{Daikin}', 'Trần Bí Mật', 'person', '2026-01-03', 'Hợp đồng kín', 'Lời khen kín', 'Trần Bí Mật'
		FROM project_type WHERE slug = $3 RETURNING id::text`, d.slug+suffix, oldArticle, d.slug+"-loai")
}

func TestProposeProjectKeepsNumbersAndClient(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	id := d.seedProject("")
	category := d.value("SELECT id::text FROM categories WHERE slug = 'seed-danh-muc'")
	service := d.value("INSERT INTO services (title, slug) VALUES ('Dịch vụ', $1) RETURNING id::text", d.slug+"-dv")
	row := func(without string) string {
		return d.value("SELECT (to_jsonb(x) - 'updated_at' - string_to_array($2, ','))::text FROM projects x WHERE id = $1", id, without)
	}
	args := func(action string, extra map[string]any) map[string]any {
		return with(map[string]any{"type": "project", "action": action, "id": id, "expected_updated_at": d.readAt("projects", id)}, extra)
	}
	fields := func(sent map[string]any) map[string]any { return args("update", map[string]any{"fields": sent}) }

	d.refuse(user, "propose", "NO_CHANGE", fields(map[string]any{"completed_at": "2026-01-02", "floors": 2}))
	before := row("title,ward,description")
	edit := args("update", map[string]any{"fields": map[string]any{"title": "Mới", "ward": "Tân Bình"}, "body_edits": block("delete", 0, "")})
	proposed := d.fullRound(user, approver, edit)
	if got := asJSON(proposed["changed"]); got != `["body","title","ward"]` {
		t.Errorf("changed = %s", got)
	}
	if after := row("title,ward,description"); after != before {
		t.Errorf("lost fields:\nwas %s\nnow %s", before, after)
	}
	if got := d.value("SELECT concat_ws('|', title, ward, description::text) FROM projects WHERE id = $1", id); !strings.HasPrefix(got, "Mới|Tân Bình|") || strings.Contains(got, "Bỏ qua") {
		t.Errorf("row = %s", got)
	}

	sent := d.adminSends("project", projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore}, user, id,
		`{"title":"Từ admin","client_name":"Lê Kín Đáo","testimonial_quote":"Khen mới kín"}`)
	edited := d.propose(user, with(fields(map[string]any{"floors": "", "completed_at": "", "brands": []any{"Daikin", "LG"}, "service_ids": []any{service},
		"categories": []any{map[string]any{"category_id": strings.ToUpper(category), "condition": "used"}, map[string]any{"category_id": category, "condition": "new"}}}), sent))
	shown, err := callWrite(user.session, "changes", map[string]any{"id": edited["change_id"]})
	if err != nil || shown.IsError {
		t.Fatalf("changes: %v %s", err, textOf(shown))
	}
	for _, secret := range []string{"Kín", "kín", "Bí Mật", "person"} {
		if strings.Contains(textOf(shown)+asJSON(edited), secret) {
			t.Errorf("leaks %q: %s", secret, textOf(shown))
		}
	}
	d.mustApprove(approver, edited)
	if got := d.value(`SELECT concat_ws('|', title, ward, floors IS NULL, completed_at IS NULL, indoor_units, brands::text, client_name, client_kind, client_consent_at IS NOT NULL,
			client_consent_note, testimonial_quote, testimonial_author, (SELECT string_agg(condition::text, ',' ORDER BY condition::text) FROM project_category WHERE project_id = p.id),
			(SELECT service_id FROM project_service WHERE project_id = p.id)) FROM projects p WHERE id = $1`, id); got !=
		"Từ admin|Tân Bình|t|t|4|{Daikin,LG}|Lê Kín Đáo|person|t|Hợp đồng kín|Khen mới kín|Trần Bí Mật|new,used|"+service {
		t.Errorf("row = %s", got)
	}

	for name, sent := range map[string]map[string]any{
		"client name":    {"client_name": "Lê A"},
		"client kind":    {"client_kind": "business"},
		"foreign image":  {"images": []any{map[string]any{"url": "https://ngoai.example.org/la.webp"}}},
		"image role":     {"images": []any{map[string]any{"url": ownImage, "role": "khac"}}},
		"negative":       {"floors": -1},
		"no condition":   {"categories": []any{map[string]any{"category_id": category}}},
		"bad condition":  {"categories": []any{map[string]any{"category_id": category, "condition": "hong"}}},
		"description":    {"description": map[string]any{}},
		"publish gaps":   {"is_published": true},
		"precision word": {"completed_precision": "tuần"},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			text := d.refuse(user, "propose", "VALIDATION_ERROR", fields(sent))
			if name == "publish gaps" && (!strings.Contains(text, "3 ảnh") || !strings.Contains(text, "ngày hoàn thành")) {
				t.Errorf("gaps = %s", text)
			}
		})
	}
	d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
	d.fullRound(writer, approver, args("delete", nil))
	d.fullRound(user, approver, args("restore", nil))
}

func TestProposeProjectCreateAndReadyToPublish(t *testing.T) {
	d := startDesk(t)
	approver, user := d.hire("admin"), d.hire("user")
	d.seedProject("")
	category := d.value("SELECT id::text FROM categories WHERE slug = 'seed-danh-muc'")
	service := d.value("INSERT INTO services (title, slug) VALUES ('Dịch vụ', $1) RETURNING id::text", d.slug+"-dv")
	create := map[string]any{"type": "project", "action": "create"}
	open := d.propose(user, with(create, map[string]any{"body": "Thân", "fields": map[string]any{"title": "Tạo", "slug": d.slug + "-tao", "province": "HCM", "indoor_units": 4, "floors": 9}}))
	if got := asJSON(open["changed"]); !strings.Contains(got, `"body"`) || !strings.Contains(got, `"province"`) || strings.Contains(got, "client") {
		t.Errorf("changed = %s", got)
	}
	images := []any{}
	for i := range 3 {
		images = append(images, map[string]any{"url": fmt.Sprintf("https://anh.example.com/%d.webp", i), "alt": "Ảnh", "role": "after"})
	}
	d.fullRound(user, approver, with(create, editing(open, map[string]any{"fields": map[string]any{"is_published": true, "floors": "", "brands": []any{"Daikin"}, "images": images,
		"project_type_id": d.value("SELECT id::text FROM project_type WHERE slug = $1", d.slug+"-loai"), "service_ids": []any{service},
		"categories": []any{map[string]any{"category_id": category, "condition": "new"}}, "completed_at": "2026-03-04", "completed_precision": "month"}})))
	if got := d.value(`SELECT concat_ws('|', title, is_published, province, indoor_units, floors IS NULL, completed_at, client_name, jsonb_array_length(images), description::text LIKE '%Thân%')
		FROM projects WHERE slug = $1`, d.slug+"-tao"); got != "Tạo|t|HCM|4|t|2026-03-04||3|t" {
		t.Errorf("created = %s", got)
	}
}

func TestProposeCreateKeepsTheClientOfADeletedProject(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	project := d.seedProject("-xoa")
	projectType := d.value("SELECT id::text FROM project_type WHERE slug = $1", d.slug+"-loai")
	d.exec(t, "UPDATE projects SET deleted_at = now() WHERE id = $1", project)
	d.exec(t, "UPDATE project_type SET deleted_at = now() WHERE id = $1", projectType)
	client := func() string {
		return d.value("SELECT concat_ws('|', deleted_at IS NOT NULL, "+clientColumns+") FROM projects WHERE id = $1", project)
	}
	before := client()

	text := d.refuse(writer, "propose", "VALIDATION_ERROR", map[string]any{"type": "project", "action": "create", "fields": map[string]any{"title": "Tạo", "slug": d.slug + "-xoa"}})
	if !strings.Contains(text, project) || !strings.Contains(text, "restore") {
		t.Errorf("project: %s", text)
	}
	open := d.propose(writer, map[string]any{"type": "project_type", "action": "create", "fields": map[string]any{"name": "Tạo", "slug": d.slug + "-loai-khac"}})
	for _, args := range []map[string]any{
		{"type": "project_type", "action": "create", "fields": map[string]any{"name": "Tạo", "slug": d.slug + "-loai"}},
		editing(open, map[string]any{"type": "project_type", "action": "create", "fields": map[string]any{"slug": d.slug + "-loai"}}),
	} {
		if text := d.refuse(writer, "propose", "VALIDATION_ERROR", args); !strings.Contains(text, projectType) || !strings.Contains(text, "quản trị") || strings.Contains(text, "restore") {
			t.Errorf("project_type: %s", text)
		}
	}
	if client() != before || !strings.Contains(before, "Trần Bí Mật") {
		t.Errorf("client:\nwas %s\nnow %s", before, client())
	}
}

func TestProposeProjectType(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	category := d.value("SELECT id::text FROM categories WHERE slug = 'seed-danh-muc'")
	id, _ := d.fullRound(user, approver, map[string]any{"type": "project_type", "action": "create", "body": "Thân", "fields": map[string]any{"name": "Gốc", "slug": d.slug,
		"image": ownImage, "is_featured": true, "order_index": 3, "category_ids": []any{category}, "meta_title": "SEO", "meta_description": "Mô tả"}})["entity_id"].(string)
	rest := func() string {
		return d.value("SELECT (to_jsonb(x) - 'name' - 'updated_at')::text || (SELECT string_agg(category_id::text, ',') FROM project_type_category WHERE project_type_id = x.id) FROM project_type x WHERE id = $1", id)
	}
	before := rest()
	args := func(action string, fields map[string]any) map[string]any {
		out := map[string]any{"type": "project_type", "action": action, "id": id, "expected_updated_at": d.readAt("project_type", id)}
		if fields != nil {
			out["fields"] = fields
		}
		return out
	}
	if got := asJSON(d.fullRound(user, approver, args("update", map[string]any{"name": "Mới"}))["changed"]); got != `["name"]` || rest() != before {
		t.Errorf("changed = %s\nwas %s\nnow %s", got, before, rest())
	}
	d.refuse(user, "propose", "VALIDATION_ERROR", args("update", map[string]any{"image": "https://ngoai.example.org/la.webp"}))
	d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
	d.fullRound(writer, approver, args("delete", nil))
	d.refuse(writer, "propose", "VALIDATION_ERROR", args("restore", nil))
}
