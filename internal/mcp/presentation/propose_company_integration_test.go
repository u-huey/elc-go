//go:build integration

package presentation_test

import (
	"strings"
	"testing"

	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
)

const googleMap = `<iframe src="https://www.google.com/maps/embed"></iframe>`

func TestProposeBranchKeepsItsWholeAddress(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	create := map[string]any{"type": "branch", "action": "create", "body": "Một\n\nHai", "fields": map[string]any{"name": "Kho", "slug": d.slug, "address": "1 A", "phone": "0281",
		"email": "kho@example.com", "maps_url": "https://maps.google.com/x", "maps_embed": googleMap, "province_name": "HCM", "ward_name": "Gò Vấp", "postal_code": "700000",
		"name_align": "left", "images": []any{map[string]any{"url": ownImage, "alt": "ảnh"}}, "order_index": 3, "meta_title": "SEO", "meta_description": "Mô tả"}}
	id, _ := d.fullRound(user, approver, create)["entity_id"].(string)
	if got := d.value("SELECT concat_ws('|', name, is_published, description::text LIKE '%Hai%') FROM branches WHERE id = $1", id); got != "Kho|f|t" {
		t.Errorf("created = %s", got)
	}
	args := func(action string, extra map[string]any) map[string]any {
		return with(map[string]any{"type": "branch", "action": action, "id": id, "expected_updated_at": d.readAt("branches", id)}, extra)
	}
	update := func(fields map[string]any) map[string]any { return args("update", map[string]any{"fields": fields}) }
	rest := func() string {
		return d.value("SELECT (to_jsonb(x) - 'ward_name' - 'order_index' - 'updated_at' - 'description')::text FROM branches x WHERE id = $1", id)
	}
	before := rest()

	sent := d.adminSends("branch", branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore}, user, id, `{"order_index":7}`)
	edited := d.fullRound(user, approver, with(args("update", map[string]any{"fields": map[string]any{"ward_name": "Tân Bình"}, "body_edits": block("replace", 0, "Ba")}), sent))
	if got := asJSON(edited["changed"]); got != `["body","order_index","ward_name"]` {
		t.Errorf("changed = %s", got)
	}
	if rest() != before {
		t.Errorf("lost fields:\nwas %s\nnow %s", before, rest())
	}
	if got := d.value("SELECT concat_ws('|', province_name, ward_name, postal_code, order_index, description::text LIKE '%Ba%Hai%') FROM branches WHERE id = $1", id); got != "HCM|Tân Bình|700000|7|t" {
		t.Errorf("address = %s", got)
	}

	for name, fields := range map[string]map[string]any{
		"javascript":     {"maps_url": "javascript:alert(1)"},
		"http":           {"maps_url": "http://maps.google.com/x"},
		"inside":         {"maps_url": "/ban-do"},
		"backslash":      {"maps_url": `https://maps.google.com\x`},
		"control char":   {"maps_url": "https://maps.google.com/\tx"},
		"foreign embed":  {"maps_embed": `<iframe src="https://evil.example.org"></iframe>`},
		"script embed":   {"maps_embed": "<script>alert(1)</script>"},
		"foreign image":  {"images": []any{map[string]any{"url": "https://ngoai.example.org/la.webp"}}},
		"description":    {"description": "x"},
		"emptied name":   {"name": ""},
		"unknown fields": {"province": "HCM"},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(user, "propose", "VALIDATION_ERROR", update(fields))
		})
	}
	confirmed := map[string]any{"confirm_name": "Kho"}
	d.refuse(user, "propose", "FORBIDDEN", args("delete", confirmed))
	d.refuse(writer, "propose", "VALIDATION_ERROR", args("delete", nil))
	d.refuse(writer, "propose", "VALIDATION_ERROR", args("restore", nil))
	d.fullRound(writer, approver, args("delete", confirmed))
}

func TestProposeContact(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	create := func(channel, value string) map[string]any {
		return map[string]any{"type": "contact", "action": "create", "fields": map[string]any{"type": channel, "value": value, "label": "Bán hàng", "order_index": 2}}
	}
	open := d.propose(user, create("zalo", d.slug))
	d.refuse(user, "propose", "OPEN_EXISTS", create("zalo", d.slug))
	d.refuse(user, "propose", "VALIDATION_ERROR", map[string]any{"type": "contact", "action": "create", "change_id": open["change_id"], "version": open["version"],
		"fields": map[string]any{"type": "website"}})
	id, _ := open["entity_id"].(string)
	d.mustApprove(approver, open)
	row := func() string {
		return d.value("SELECT concat_ws('|', type, value, COALESCE(label, '-'), is_active, order_index) FROM contacts WHERE id = $1", id)
	}
	if want := "zalo|" + d.slug + "|Bán hàng|f|2"; row() != want {
		t.Errorf("created = %s, want %s", row(), want)
	}
	args := func(action string, extra map[string]any) map[string]any {
		return with(map[string]any{"type": "contact", "action": action, "id": id, "expected_updated_at": d.readAt("contacts", id)}, extra)
	}
	update := func(fields map[string]any) map[string]any { return args("update", map[string]any{"fields": fields}) }
	stale := update(map[string]any{"order_index": 9})
	if got := asJSON(d.fullRound(user, approver, update(map[string]any{"is_active": true, "label": ""}))["changed"]); got != `["is_active","label"]` {
		t.Errorf("changed = %s", got)
	}
	if want := "zalo|" + d.slug + "|-|t|2"; row() != want {
		t.Errorf("updated = %s, want %s", row(), want)
	}
	d.refuse(user, "propose", "BASE_CHANGED", stale)

	for name, fields := range map[string]map[string]any{
		"javascript":     {"type": "website", "value": "javascript:alert(1)//" + d.slug},
		"data":           {"type": "youtube", "value": "data:text/html," + d.slug},
		"only the type":  {"type": "website"},
		"protocol less":  {"type": "tiktok", "value": "//evil.example.org"},
		"backslash":      {"type": "facebook", "value": `x\evil.example.org`},
		"http lookalike": {"value": "httpx:" + d.slug},
		"unknown type":   {"type": "hotline"},
		"href":           {"href": "https://evil.example.org"},
		"no value":       {"value": ""},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(user, "propose", "VALIDATION_ERROR", update(fields))
		})
	}
	d.exec(t, "UPDATE contacts SET type = 'website', value = 'javascript:' || $2 WHERE id = $1", id, d.slug)
	d.fullRound(user, approver, update(map[string]any{"is_active": false}))

	confirmed := func(value string) map[string]any { return args("delete", map[string]any{"confirm_name": value}) }
	d.refuse(user, "propose", "FORBIDDEN", confirmed("javascript:"+d.slug))
	d.refuse(writer, "propose", "VALIDATION_ERROR", args("delete", nil))
	d.refuse(writer, "propose", "VALIDATION_ERROR", confirmed("Bán hàng"))
	d.fullRound(writer, approver, confirmed("javascript:"+d.slug))
	if got := d.value("SELECT count(*)::text FROM contacts WHERE id = $1", id); got != "0" {
		t.Errorf("contact still there: %s", got)
	}
}

func TestProposedContactLinksAreUsable(t *testing.T) {
	d := startDesk(t)
	user := d.hire("user")
	for channel, value := range map[string]string{
		"phone": "0281 " + d.slug, "email": d.slug + "@example.com", "facebook": d.slug, "messenger": d.slug, "zalo": d.slug,
		"tiktok": "https://www.tiktok.com/@" + d.slug, "youtube": "https://www.youtube.com/@" + d.slug, "website": "https://example.com/" + d.slug,
	} {
		proposed := d.propose(user, map[string]any{"type": "contact", "action": "create", "fields": map[string]any{"type": channel, "value": value}})
		if !strings.Contains(asJSON(proposed["changed"]), "value") {
			t.Errorf("%s: %v", channel, proposed)
		}
	}
}
