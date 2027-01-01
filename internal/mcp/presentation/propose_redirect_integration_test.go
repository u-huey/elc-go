//go:build integration

package presentation_test

import (
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func startRedirectDesk(t *testing.T) desk {
	t.Helper()
	d := startDesk(t)
	d.exec(t, "DELETE FROM redirect_drafts")
	t.Cleanup(func() {
		d.exec(t, "DELETE FROM redirect_drafts")
		d.exec(t, "DELETE FROM redirect_history WHERE from_path LIKE '%' || $1 || '%'", d.slug)
	})
	return d
}

func (d desk) readOne(who author, kind, id string) map[string]any {
	d.t.Helper()
	result, err := who.session.CallTool(d.t.Context(), &sdk.CallToolParams{Name: "get", Arguments: map[string]any{"type": kind, "ids": []string{id}}})
	if err != nil || result.IsError {
		d.t.Fatalf("get %s %s: %v %s", kind, id, err, textOf(result))
	}
	items, _ := result.StructuredContent.(map[string]any)["items"].([]any)
	if len(items) != 1 {
		d.t.Fatalf("get %s %s: %v", kind, id, items)
	}
	return items[0].(map[string]any)
}

func (d desk) newRedirect(suffix, to string) map[string]any {
	return map[string]any{"type": "redirect", "action": "create", "fields": map[string]any{"from_path": "/" + d.slug + suffix, "to_path": to}}
}

func (d desk) onRedirect(who author, action, id string, fields map[string]any) map[string]any {
	d.t.Helper()
	args := map[string]any{"type": "redirect", "action": action, "id": id, "expected_updated_at": d.readOne(who, "redirect", id)["updated_at"]}
	if fields != nil {
		args["fields"] = fields
	}
	return args
}

func (d desk) releaseNow(who author, fields map[string]any) map[string]any {
	d.t.Helper()
	digest := d.readOne(who, "redirect_release", redirect.ReleaseID)["draft_digest"]
	return map[string]any{"type": "redirect_release", "action": "update", "id": redirect.ReleaseID,
		"fields": with(map[string]any{"expected_draft": digest}, fields)}
}

func TestRedirectGoesFromDraftToReleaseToTheWeb(t *testing.T) {
	d := startRedirectDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	path := "/" + d.slug
	web := d.web() + d.value("SELECT count(*)::text FROM redirects")

	drafted := d.propose(writer, d.newRedirect("", "/dich-vu/"))
	id, _ := drafted["entity_id"].(string)
	if got := asJSON(drafted); got != `{"changed":["from_path","to_path"],"entity_id":"`+id+`","from_path":"`+path+`","review_url":"https://web.example.com/admin/redirects","status":"draft","to_path":"/dich-vu"}` {
		t.Errorf("drafted = %s", got)
	}
	d.propose(writer, d.onRedirect(writer, "update", id, map[string]any{"to_path": "/lien-he", "note": "đổi đích"}))
	if d.web()+d.value("SELECT count(*)::text FROM redirects") != web {
		t.Error("a draft row changed the web")
	}
	if got := d.value("SELECT concat_ws('|', to_path, note, is_active, via, cardinality(authors)) FROM redirect_drafts"); got != "/lien-he|đổi đích|t|mcp|1" {
		t.Errorf("row = %s", got)
	}
	if got := d.limits(writer); got != `{"open_left":20,"writes_left_today":48}` {
		t.Errorf("limits = %s", got)
	}
	if got := d.value(`SELECT concat_ws('|', count(*), count(change_id), min(entity_type), min(entity_id::text)) FROM mcp_audit WHERE user_id = $1 AND action = 'propose'`, writer.userID); got != "2|0|redirect_draft|"+id {
		t.Errorf("audit = %s", got)
	}

	sent := d.fullRound(writer, approver, d.releaseNow(writer, map[string]any{"note": "đợt một"}))
	if got := asJSON(sent["changed"]); got != `["drafts","note"]` {
		t.Errorf("changed = %s", got)
	}
	if got := d.value("SELECT concat_ws('|', status, target, (SELECT count(*) FROM redirect_drafts)) FROM urls WHERE path = $1", path); got != "redirect|/lien-he|0" {
		t.Errorf("url = %s", got)
	}

	live := d.value("SELECT id::text FROM redirects WHERE from_path = $1", path)
	d.refuse(writer, "propose", "CONFLICT", d.newRedirect("", "/"))
	d.refuse(writer, "propose", "NO_CHANGE", d.onRedirect(writer, "update", live, map[string]any{"to_path": "/lien-he"}))
	d.propose(writer, d.onRedirect(writer, "update", live, map[string]any{"is_active": false}))
	d.propose(writer, d.onRedirect(writer, "delete", live, nil))
	d.refuse(writer, "propose", "NO_CHANGE", d.onRedirect(writer, "delete", live, nil))
	d.mustApprove(approver, d.propose(writer, d.releaseNow(writer, nil)))
	if got := d.value("SELECT count(*)::text FROM redirects WHERE from_path = $1", path); got != "0" {
		t.Error("the approved delete left the redirect")
	}
}

func TestRedirectDraftOfSomeoneElseIsNeverOverwritten(t *testing.T) {
	d := startRedirectDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	d.exec(t, "UPDATE users SET name = '' WHERE id = $1", other.userID)
	theirs, _ := d.propose(other, d.newRedirect("", "/"))["entity_id"].(string)
	mine, _ := d.propose(writer, d.newRedirect("-cua-toi", "/"))["entity_id"].(string)
	for _, args := range []map[string]any{
		d.newRedirect("", "/lien-he"),
		d.onRedirect(writer, "update", theirs, map[string]any{"to_path": "/lien-he"}),
	} {
		if text := d.refuse(writer, "propose", "OPEN_BY_OTHER", args); !strings.Contains(text, "chưa đặt tên") || strings.Contains(text, "@") {
			t.Errorf("name: %s", text)
		}
	}
	shared := d.onRedirect(writer, "update", mine, map[string]any{"to_path": "/lien-he"})
	d.exec(t, "UPDATE redirect_drafts SET authors = authors || $1::text WHERE drafted_by = $2", other.userID, writer.userID)
	d.refuse(writer, "propose", "OPEN_BY_OTHER", shared)
	d.exec(t, "UPDATE redirect_drafts SET authors = ARRAY[drafted_by]")

	if text := d.refuse(writer, "propose", "OPEN_EXISTS", d.newRedirect("-cua-toi", "/lien-he")); !strings.Contains(text, mine) {
		t.Errorf("no id in %s", text)
	}
	d.propose(writer, shared)
	d.refuse(writer, "propose", "BASE_CHANGED", shared)

	sent := d.propose(writer, d.releaseNow(writer, nil))
	d.refuse(other, "propose", "OPEN_BY_OTHER", d.newRedirect("-moi", "/"))
	d.refuse(other, "propose", "OPEN_BY_OTHER", d.releaseNow(other, map[string]any{"note": "chen"}))
	d.refuse(other, "propose", "OPEN_BY_OTHER", with(d.releaseNow(other, map[string]any{"note": "chen"}), editing(sent, nil)))
	if text := d.refuse(other, "withdraw", "OPEN_BY_OTHER", editing(sent, nil)); strings.Contains(text, "@") {
		t.Errorf("name: %s", text)
	}
	if text := d.refuse(writer, "propose", "OPEN_EXISTS", d.newRedirect("-moi", "/")); !strings.Contains(text, sent["change_id"].(string)) {
		t.Errorf("no change_id in %s", text)
	}
	if status, body := d.approve(other, sent); status != 403 || !strings.Contains(body, "SELF_APPROVAL") {
		t.Errorf("a drafter approves: %d %s", status, body)
	}
}

func TestRedirectReleaseNeedsTheDraftThatWasRead(t *testing.T) {
	d := startRedirectDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	d.refuse(writer, "propose", "VALIDATION_ERROR", d.releaseNow(writer, nil))
	d.propose(writer, d.newRedirect("", "/"))
	stale := d.releaseNow(writer, nil)
	d.propose(other, d.newRedirect("-hai", "/"))
	d.refuse(writer, "propose", "BASE_CHANGED", stale)
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(stale, map[string]any{"fields": map[string]any{"note": "thiếu"}}))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(stale, map[string]any{"expected_updated_at": "2027-01-01T00:00:00.000000Z"}))

	fresh := d.releaseNow(writer, map[string]any{"note": "một"})
	sent := d.propose(writer, fresh)
	d.refuse(writer, "propose", "OPEN_EXISTS", fresh)
	d.refuse(writer, "propose", "NO_CHANGE", with(fresh, editing(sent, nil)))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(fresh, editing(sent, map[string]any{"fields": map[string]any{"note": "hai"}})))
	edited := d.propose(writer, with(d.releaseNow(writer, map[string]any{"note": "hai"}), editing(sent, nil)))
	d.exec(t, "UPDATE redirect_drafts SET note = 'sửa trên admin' WHERE drafted_by = $1", other.userID)
	for _, args := range []map[string]any{d.releaseNow(writer, map[string]any{"note": "ba"}), with(fresh, map[string]any{"fields": with(fresh["fields"].(map[string]any), map[string]any{"note": "ba"})})} {
		d.refuse(writer, "propose", "BASE_CHANGED", with(args, editing(edited, nil)))
	}
	if result, err := callWrite(writer.session, "withdraw", editing(edited, nil)); err != nil || result.IsError {
		t.Fatalf("withdraw: %v %s", err, textOf(result))
	}

	d.exec(t, "DELETE FROM redirect_drafts")
	d.propose(writer, d.newRedirect("-vong-a", "/"+d.slug+"-vong-b"))
	d.propose(writer, d.newRedirect("-vong-b", "/"+d.slug+"-vong-a"))
	if text := d.refuse(writer, "propose", "VALIDATION_ERROR", d.releaseNow(writer, nil)); !strings.Contains(text, "/"+d.slug+"-vong-b") {
		t.Errorf("the looping row is not named: %s", text)
	}
}

func TestRedirectRefusals(t *testing.T) {
	d := startRedirectDesk(t)
	writer, user := d.hire("admin"), d.hire("user")
	id, _ := d.propose(user, d.newRedirect("", "/"))["entity_id"].(string)
	d.exec(t, "INSERT INTO redirects (from_path, to_path) VALUES ($1, '/')", "/"+d.slug+"-song")
	live := d.value("SELECT id::text FROM redirects WHERE from_path = $1", "/"+d.slug+"-song")
	d.refuse(user, "propose", "FORBIDDEN", d.onRedirect(user, "delete", live, nil))
	d.refuse(user, "propose", "FORBIDDEN", d.releaseNow(user, nil))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.onRedirect(user, "update", id, map[string]any{"is_active": false}))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.onRedirect(user, "update", id, map[string]any{"from_path": "/khac"}))
	d.refuse(user, "propose", "VALIDATION_ERROR", with(d.onRedirect(user, "update", id, map[string]any{"note": "a"}), map[string]any{"change_id": id, "version": 1}))
	d.refuse(user, "propose", "VALIDATION_ERROR", map[string]any{"type": "redirect", "action": "update", "id": id, "fields": map[string]any{"note": "a"}})
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(d.newRedirect("-x", "/"), map[string]any{"action": "restore"}))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.newRedirect("-x", "/a?x=1"))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.newRedirect("-x", "/%5Cevil.com"))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.newRedirect("-x", "/%255Cevil.com"))
	d.refuse(user, "propose", "VALIDATION_ERROR", d.newRedirect("-son%2567", "/"))
	d.refuse(user, "propose", "VALIDATION_ERROR", with(d.newRedirect("-x", "/"), map[string]any{"fields": map[string]any{"from_path": "/admin/x", "to_path": "/"}}))
	missing := with(d.onRedirect(user, "update", id, map[string]any{"note": "a"}), map[string]any{"id": redirect.ReleaseID})
	d.refuse(user, "propose", "NOT_FOUND", missing)
	d.exec(t, "UPDATE redirect_drafts SET drafted_by = $1, authors = ARRAY[$1::text]", writer.userID)
	d.refuse(writer, "propose", "VALIDATION_ERROR", d.onRedirect(writer, "delete", id, nil))

	d.exec(t, "INSERT INTO mcp_draft_writes (actor) SELECT $1::uuid FROM generate_series(1, 49)", user.userID)
	d.refuse(user, "propose", "LIMIT_REACHED", d.newRedirect("-51", "/"))
}

func TestRedirectNeverAddsAnotherUnicodeFormOfAPath(t *testing.T) {
	d := startRedirectDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	const composed, decomposed = "-m\u00e1y", "-ma\u0301y"
	path := func(suffix string) string { return "/" + d.slug + suffix }
	both := func() {
		t.Helper()
		d.refuse(writer, "propose", "CONFLICT", d.newRedirect(composed, "/"))
		d.refuse(writer, "propose", "CONFLICT", d.newRedirect("-khac", path(composed)))
	}
	percent, _ := d.propose(writer, d.newRedirect("-100%25", "/"))["entity_id"].(string)
	d.propose(writer, d.onRedirect(writer, "update", percent, map[string]any{"note": "giữ dấu %"}))
	d.exec(t, "DELETE FROM redirect_drafts")
	d.refuse(writer, "propose", "VALIDATION_ERROR", d.newRedirect(decomposed, "/"))
	d.refuse(writer, "propose", "VALIDATION_ERROR", d.newRedirect("-khac", path("-ma%CC%81y")))

	d.exec(t, "INSERT INTO urls (path, status) VALUES ($1, 'undecided')", path(decomposed))
	both()
	d.exec(t, "DELETE FROM urls WHERE path = $1", path(decomposed))

	d.exec(t, "INSERT INTO redirect_drafts (from_path, action, to_path, drafted_by, authors) VALUES ($1, 'upsert', '/', $2, ARRAY[$2::text])", path(decomposed), other.userID)
	both()
	d.exec(t, "UPDATE redirect_drafts SET drafted_by = $1, authors = ARRAY[$1::text]", writer.userID)
	draft := d.value("SELECT md5(from_path)::uuid::text FROM redirect_drafts")
	d.refuse(writer, "propose", "VALIDATION_ERROR", d.onRedirect(writer, "update", draft, map[string]any{"note": "a"}))
	d.exec(t, "DELETE FROM redirect_drafts")

	d.exec(t, "INSERT INTO redirects (from_path, to_path) VALUES ($1, '/')", path(decomposed))
	both()
	live := d.value("SELECT id::text FROM redirects WHERE from_path = $1", path(decomposed))
	d.propose(writer, d.onRedirect(writer, "update", live, map[string]any{"to_path": "/lien-he"}))
	d.exec(t, "DELETE FROM redirect_drafts")
	d.exec(t, "INSERT INTO redirects (from_path, to_path) VALUES ($1, '/')", path(composed))
	d.refuse(writer, "propose", "CONFLICT", d.onRedirect(writer, "update", live, map[string]any{"to_path": "/lien-he"}))
	d.propose(writer, d.onRedirect(writer, "delete", live, nil))
}
