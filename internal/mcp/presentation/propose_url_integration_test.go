//go:build integration

package presentation_test

import "testing"

func (d desk) seedURL(path, status string, keepGone bool) {
	d.t.Helper()
	d.exec(d.t, "INSERT INTO urls (path, status, keep_gone, note) VALUES ($1, $2, $3, 'ghi chú cũ')", path, status, keepGone)
}

func (d desk) urlRow(path string) string {
	d.t.Helper()
	return d.value("SELECT concat_ws('|', status, keep_gone, note) FROM urls WHERE path = $1", path)
}

func (d desk) decide(who author, path string, fields map[string]any) map[string]any {
	d.t.Helper()
	result, err := callWrite(who.session, "get", map[string]any{"type": "url", "ids": []string{path}})
	if err != nil || result.IsError {
		d.t.Fatalf("get %s: %v %s", path, err, textOf(result))
	}
	body, _ := result.StructuredContent.(map[string]any)
	items, _ := body["items"].([]any)
	if len(items) != 1 {
		d.t.Fatalf("get %s: %v", path, body)
	}
	item, _ := items[0].(map[string]any)
	return map[string]any{"type": "url", "action": "update", "id": path, "expected_updated_at": item["updated_at"], "fields": fields}
}

func TestProposeURLDecision(t *testing.T) {
	d := startDesk(t)
	user, approver := d.hire("user"), d.hire("admin")
	path := "/" + d.slug + "/Máy-Lạnh"
	d.seedURL(path, "undecided", false)
	d.seedURL("/"+d.slug+"/máy-lạnh", "undecided", false)

	gone := d.fullRound(user, approver, d.decide(user, path, map[string]any{"decision": "gone"}))
	if got := asJSON(gone["changed"]); got != `["decision"]` {
		t.Errorf("changed = %s", got)
	}
	if got := d.urlRow(path); got != "gone|t|ghi chú cũ" {
		t.Errorf("gone = %s", got)
	}
	if got := d.urlRow("/" + d.slug + "/máy-lạnh"); got != "undecided|f|ghi chú cũ" {
		t.Errorf("the lower-case path changed too: %s", got)
	}
	id := d.value("SELECT md5($1::text)::uuid::text", path)
	if got := d.value("SELECT concat_ws('|', entity_type, entity_id) FROM mcp_audit WHERE user_id = $1 AND action = 'propose'", user.userID); got != "url_decision|"+id || gone["entity_id"] != id {
		t.Errorf("audit = %s, proposed = %v, want %s", got, gone["entity_id"], id)
	}

	d.fullRound(user, approver, d.decide(user, path, map[string]any{"decision": "undo", "note": "làm lại"}))
	if got := d.urlRow(path); got != "undecided|f|làm lại" {
		t.Errorf("undone = %s", got)
	}
}

func TestProposeURLDecisionEditsItsOpenRequest(t *testing.T) {
	d := startDesk(t)
	user, other, approver := d.hire("user"), d.hire("admin"), d.hire("admin")
	path := "/" + d.slug
	d.seedURL(path, "undecided", false)
	args := d.decide(user, path, map[string]any{"decision": "gone"})
	open := d.propose(user, args)
	d.refuse(user, "propose", "OPEN_EXISTS", args)
	d.refuse(other, "propose", "OPEN_BY_OTHER", args)

	edit := with(args, map[string]any{"change_id": open["change_id"], "version": open["version"], "fields": map[string]any{"note": "trang cũ"}})
	edited := d.propose(user, edit)
	d.refuse(user, "propose", "VERSION_MISMATCH", edit)
	d.refuse(user, "propose", "NO_CHANGE", with(edit, map[string]any{"version": edited["version"]}))
	d.mustApprove(approver, edited)
	if got := d.urlRow(path); got != "gone|t|trang cũ" {
		t.Errorf("approved = %s", got)
	}
}

func TestProposeURLDecisionRefuses(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("super_admin")
	d.news("-song")
	live := d.value("SELECT path FROM urls WHERE status = 'live' AND path LIKE '%' || $1", d.slug+"-song")
	path := "/" + d.slug
	d.seedURL(path, "undecided", false)
	gone := map[string]any{"decision": "gone"}
	stale := d.decide(writer, path, gone)
	missing := with(stale, map[string]any{"id": "/" + d.slug + "-khong-co"})
	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"live page":       {"VALIDATION_ERROR", d.decide(writer, live, gone)},
		"nothing to undo": {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"decision": "undo"})},
		"other decision":  {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"decision": "live"})},
		"no decision":     {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"note": "x"})},
		"blank note":      {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"decision": "gone", "note": " "})},
		"masked note":     {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"decision": "gone", "note": "[đã che] bảo"})},
		"path as field":   {"VALIDATION_ERROR", d.decide(writer, path, map[string]any{"decision": "gone", "path": live})},
		"hashed id":       {"VALIDATION_ERROR", with(stale, map[string]any{"id": d.value("SELECT md5($1::text)::uuid::text", path)})},
		"no read time":    {"VALIDATION_ERROR", with(stale, map[string]any{"expected_updated_at": ""})},
		"delete":          {"VALIDATION_ERROR", with(stale, map[string]any{"action": "delete"})},
		"unknown path":    {"NOT_FOUND", missing},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}
	d.exec(t, "UPDATE urls SET changed_at = changed_at + interval '1 microsecond' WHERE path = $1", path)
	d.refuse(writer, "propose", "BASE_CHANGED", stale)
}
