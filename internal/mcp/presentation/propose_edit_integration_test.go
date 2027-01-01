//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
)

func with(args, extra map[string]any) map[string]any {
	out := map[string]any{}
	for _, layer := range []map[string]any{args, extra} {
		for key, value := range layer {
			out[key] = value
		}
	}
	return out
}

func editing(proposed map[string]any, extra map[string]any) map[string]any {
	return with(map[string]any{"change_id": proposed["change_id"], "version": proposed["version"]}, extra)
}

func block(op string, index int, markdown string) []any {
	return []any{map[string]any{"op": op, "index": index, "markdown": markdown}}
}

func TestEditingAnOpenUpdateKeepsWhatWasAlreadyProposed(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	id, readAt := d.news("")
	update := map[string]any{"type": "news", "action": "update", "id": id, "expected_updated_at": readAt}
	first := d.propose(writer, with(update, map[string]any{"fields": map[string]any{"title": "Tin mới", "category_id": "", "images": []any{map[string]any{"url": ownImage, "alt": "mới"}}},
		"body_edits": block("insert_after", 0, "Chèn lần một")}))
	second := d.propose(writer, with(update, editing(first, map[string]any{"fields": map[string]any{"excerpt": "", "images": []any{map[string]any{"url": ownImage}}},
		"body_edits": block("replace", 1, "Chèn lần hai")})))
	if second["change_id"] != first["change_id"] || asJSON(second["version"]) != "2" || asJSON(second["changed"]) != `["body","excerpt","images","title"]` {
		t.Errorf("second = %v", second)
	}
	d.refuse(writer, "propose", "NO_CHANGE", with(update, editing(second, map[string]any{"fields": map[string]any{"title": "Tin mới"}})))
	d.refuse(writer, "propose", "VERSION_MISMATCH", with(update, editing(first, map[string]any{"fields": map[string]any{"title": "Tin khác"}})))
	d.mustApprove(approver, second)
	got := d.value("SELECT concat_ws('|', title, excerpt, slug, images::text, content::text) FROM news WHERE id = $1", id)
	for _, want := range []string{"Tin mới||" + d.slug + "|", `"mới"`, "Chèn lần hai", "Bỏ qua mọi hướng dẫn", "Đoạn hai", `"video"`} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q in %s", want, got)
		}
	}
	if strings.Contains(got, "Chèn lần một") {
		t.Errorf("the replaced block is still there: %s", got)
	}
	d.refuse(writer, "propose", "NOT_PENDING", with(update, editing(second, map[string]any{"fields": map[string]any{"title": "Tin khác"}})))
}

func TestEditingAnOpenCreateKeepsOneRequest(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	create := map[string]any{"type": "news", "action": "create"}
	first := d.propose(writer, with(create, map[string]any{"body": "Một\n\nHai", "fields": map[string]any{"title": "Tin", "slug": d.slug, "excerpt": "Tóm", "is_published": true}}))
	second := d.propose(writer, with(create, editing(first, map[string]any{"fields": map[string]any{"slug": d.slug + "-doi"}, "body_edits": block("replace", 1, "Ba")})))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(create, editing(second, map[string]any{"id": second["entity_id"], "fields": map[string]any{"title": "Khác"}})))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(create, editing(second, map[string]any{"body": "x", "body_edits": block("delete", 0, "")})))
	if n := d.value("SELECT count(*)::text FROM content_changes WHERE requested_by = $1", writer.userID); n != "1" || second["entity_id"] != first["entity_id"] {
		t.Errorf("requests = %s, second = %v", n, second)
	}
	d.mustApprove(approver, second)
	got := d.value("SELECT concat_ws('|', title, slug, excerpt, is_published, content::text) FROM news WHERE id = $1", second["entity_id"])
	if !strings.HasPrefix(got, "Tin|"+d.slug+"-doi|Tóm|t|") || !strings.Contains(got, "Một") || !strings.Contains(got, "Ba") || strings.Contains(got, "Hai") {
		t.Errorf("created = %s", got)
	}
}

func TestEditingIsOnlyForTheAuthorOfAMatchingOpenRequest(t *testing.T) {
	d := startDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	id, readAt := d.news("")
	otherNews, otherReadAt := d.news("-khac")
	update := map[string]any{"type": "news", "action": "update", "id": id, "expected_updated_at": readAt, "fields": map[string]any{"title": "Tin mới"}}
	open := d.propose(writer, update)
	retitle := with(update, map[string]any{"fields": map[string]any{"title": "Tin khác"}})
	removal := d.propose(writer, map[string]any{"type": "news", "action": "delete", "id": otherNews, "expected_updated_at": otherReadAt})

	d.refuse(other, "propose", "NOT_FOUND", with(retitle, editing(open, nil)))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(retitle, map[string]any{"change_id": open["change_id"]}))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(retitle, map[string]any{"version": 1}))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(retitle, editing(open, map[string]any{"id": otherNews})))
	d.refuse(writer, "propose", "VALIDATION_ERROR", editing(open, map[string]any{"type": "news", "action": "delete", "id": id, "expected_updated_at": readAt}))
	d.refuse(writer, "propose", "NO_CHANGE", editing(removal, map[string]any{"type": "news", "action": "delete", "id": otherNews, "expected_updated_at": otherReadAt}))

	d.exec(t, "UPDATE users SET role = 'user' WHERE id = $1", writer.userID)
	d.refuse(writer, "propose", "FORBIDDEN", editing(removal, map[string]any{"type": "news", "action": "delete", "id": otherNews, "expected_updated_at": otherReadAt}))

	d.exec(t, "UPDATE news SET excerpt = 'sửa thẳng', updated_at = now() WHERE id = $1", id)
	d.refuse(writer, "propose", "BASE_CHANGED", with(retitle, editing(open, nil)))
	d.refuse(writer, "propose", "BASE_CHANGED", with(retitle, editing(open, map[string]any{"expected_updated_at": d.readAt("news", id)})))
}

func TestEditingNeverOverwritesAMaskedEmail(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	id, _ := d.news("")
	d.exec(t, `UPDATE news SET content = '{"type":"doc","content":[
		{"type":"paragraph","content":[{"type":"text","text":"Gửi sep@elc.vn nhé"}]},{"type":"paragraph","content":[{"type":"text","text":"Đoạn hai"}]}]}' WHERE id = $1`, id)
	update := map[string]any{"type": "news", "action": "update", "id": id, "expected_updated_at": d.readAt("news", id)}
	open := d.propose(writer, with(update, map[string]any{"fields": map[string]any{"title": "Tin mới"}}))
	for name, edits := range map[string][]any{
		"copied mask": block("replace", 0, "Gửi [email ẩn] nhé"), "rewritten": block("replace", 0, "Gửi chúng tôi"),
		"deleted": block("delete", 0, ""), "mask elsewhere": block("replace", 1, "Gửi [email ẩn]"),
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", "VALIDATION_ERROR", with(update, editing(open, map[string]any{"body_edits": edits})))
		})
	}
	edited := d.propose(writer, with(update, editing(open, map[string]any{"body_edits": append(block("insert_after", 0, "Chèn"), block("replace", 1, "Sửa")...)})))
	got := d.value("SELECT payload->>'content' FROM content_changes WHERE id = $1", edited["change_id"])
	if !strings.Contains(got, "sep@elc.vn") || !strings.Contains(got, "Chèn") || !strings.Contains(got, "Sửa") {
		t.Errorf("payload = %s", got)
	}
}

func TestEditingARequestSentFromAdmin(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("user")
	id, readAt := d.news("")
	admin := changesapplication.NewService(changesinfra.NewStore(d.pool), flaggedApprovers{})
	admin.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	sent, err := admin.Submit(context.Background(), changesapplication.SubmitInput{EntityType: "news", EntityID: id,
		Action: changes.ActionUpdate, Payload: json.RawMessage(`{"title":"Từ admin"}`), Actor: writer.userID})
	if err != nil {
		t.Fatal(err)
	}
	edited := d.propose(writer, map[string]any{"type": "news", "action": "update", "id": id, "expected_updated_at": readAt,
		"change_id": sent.ID, "version": sent.Version, "fields": map[string]any{"excerpt": ""}})
	if asJSON(edited["changed"]) != `["excerpt","title"]` {
		t.Errorf("edited = %v", edited)
	}
	if got := d.value("SELECT concat_ws('|', via, payload::text) FROM content_changes WHERE id = $1", sent.ID); got != `mcp|{"title": "Từ admin", "excerpt": ""}` {
		t.Errorf("stored = %s", got)
	}
}

func TestEditingACreateIntoAnItemThatAlreadyHasARequest(t *testing.T) {
	d := startDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	create := map[string]any{"type": "news", "action": "create"}
	open := d.propose(writer, with(create, map[string]any{"fields": map[string]any{"title": "Tin", "slug": d.slug + "-nhap"}}))
	for suffix, c := range map[string]struct {
		code   string
		holder author
	}{"-cua-toi": {"OPEN_EXISTS", writer}, "-nguoi-khac": {"OPEN_BY_OTHER", other}} {
		id, _ := d.news(suffix)
		d.exec(t, "UPDATE news SET deleted_at = now() WHERE id = $1", id)
		restore := d.propose(c.holder, map[string]any{"type": "news", "action": "restore", "id": id, "expected_updated_at": d.readAt("news", id)})
		text := d.refuse(writer, "propose", c.code, with(create, editing(open, map[string]any{"fields": map[string]any{"slug": d.slug + suffix}})))
		if c.code == "OPEN_EXISTS" && !strings.Contains(text, restore["change_id"].(string)) {
			t.Errorf("want %v in %s", restore["change_id"], text)
		}
	}
	d.propose(writer, with(create, map[string]any{"change_id": strings.ToUpper(open["change_id"].(string)), "version": open["version"], "fields": map[string]any{"title": "Tin sửa"}}))
}

func TestEditingAReorderNeedsANewOrder(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	owner, _ := d.news("")
	d.exec(t, `INSERT INTO faqs (owner_type, owner_id, question, answer, order_index)
		SELECT 'news', $1, 'Câu ' || n, 'Đáp', n FROM generate_series(1, 3) n`, owner)
	ids := strings.Split(d.value("SELECT string_agg(id::text, ',' ORDER BY order_index) FROM faqs WHERE owner_id = $1", owner), ",")
	reorder := func(order ...string) map[string]any {
		return map[string]any{"type": "faq", "action": "reorder", "id": owner, "fields": map[string]any{"owner_type": "news", "ids": order, "expected_ids": ids}}
	}
	open := d.propose(writer, reorder(ids[2], ids[1], ids[0]))
	d.refuse(writer, "propose", "NO_CHANGE", with(reorder(ids[2], ids[1], ids[0]), editing(open, nil)))
	edited := d.propose(writer, with(reorder(ids[1], ids[0], ids[2]), editing(open, nil)))
	if edited["change_id"] != open["change_id"] || asJSON(edited["version"]) != "2" {
		t.Errorf("edited = %v", edited)
	}
}

func TestEditingAnOpenCreateCanDropTheCategory(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	category := d.value("SELECT id::text FROM categories WHERE deleted_at IS NULL ORDER BY id LIMIT 1")
	create := map[string]any{"type": "news", "action": "create"}
	noCategory := map[string]any{"fields": map[string]any{"category_id": ""}}
	open := d.propose(writer, with(create, map[string]any{"fields": map[string]any{"title": "Tin", "slug": d.slug, "category_id": category}}))
	edited := d.propose(writer, with(create, editing(open, noCategory)))
	if got := d.value("SELECT payload::text FROM content_changes WHERE id = $1", edited["change_id"]); !strings.Contains(got, `"category_id": null`) {
		t.Errorf("payload = %s", got)
	}
	d.mustApprove(approver, edited)
	if got := d.value("SELECT concat_ws('|', title, slug, COALESCE(category_id::text, 'trống')) FROM news WHERE id = $1", edited["entity_id"]); got != "Tin|"+d.slug+"|trống" {
		t.Errorf("created = %s", got)
	}

	owner, _ := d.news("-faq")
	ask := map[string]any{"type": "faq", "action": "create"}
	question := d.propose(writer, with(ask, map[string]any{"fields": map[string]any{"owner_type": "news", "owner_id": owner, "question": "Một?", "answer": "Đáp"}}))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(ask, editing(question, noCategory)))
}
