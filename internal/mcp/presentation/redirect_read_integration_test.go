//go:build integration

package presentation_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func (r reader) seedDrafts() {
	r.t.Helper()
	r.gateway.exec(r.t, "DELETE FROM redirect_drafts")
	r.t.Cleanup(func() { r.gateway.exec(r.t, "DELETE FROM redirect_drafts") })
	other := r.gateway.connect(r.t, "user")
	r.gateway.exec(r.t, "UPDATE users SET name = 'Lan nhanvien@example.com' WHERE id = $1", other.userID)
	draft := func(path, action, to, note, by, via string) {
		r.gateway.exec(r.t, `INSERT INTO redirect_drafts (from_path, action, to_path, note, drafted_by, authors, via)
			VALUES ($1, $2, $3, $4, $5, ARRAY[$5::text], $6)`, path, action, to, note, by, via)
	}
	draft("/mcp-doc-cu", "delete", "", "", other.userID, "admin")
	draft("/mcp-doc-nhap", "upsert", "/mcp-doc-dich", "gọi 0901234567", r.userID, "mcp")
}

func TestReadRedirectsWithTheirDrafts(t *testing.T) {
	r := startReader(t, "user")
	if got := r.open("redirect", "mcp-doc-cu"); got["draft"] != nil || got["status"] != nil || !strings.HasSuffix(fmt.Sprint(got["updated_at"]), "Z") {
		t.Errorf("no draft: %v", got)
	}
	r.seedDrafts()
	drafts := r.items("find", map[string]any{"type": "redirect", "status": "draft"})
	if len(drafts) != 2 {
		t.Fatalf("drafts = %v", drafts)
	}
	live, fresh := r.open("redirect", "mcp-doc-cu"), r.open("redirect", "mcp-doc-nhap")
	if got := asJSON(live["draft"]); got != `{"action":"delete","by":"Lan [email ẩn]","mine":false,"via":"admin"}` || live["to"] != "/mcp-doc-moi" {
		t.Errorf("live = %v", live)
	}
	if got := asJSON(fresh["draft"]); got != `{"action":"upsert","by":"Nhân viên","is_active":true,"mine":true,"to_path":"/mcp-doc-dich","via":"mcp"}` {
		t.Errorf("fresh draft = %s", got)
	}
	var id, readAt string
	if err := r.gateway.pool.QueryRow(t.Context(), `SELECT md5(from_path)::uuid::text, to_char(drafted_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
		FROM redirect_drafts WHERE from_path = '/mcp-doc-nhap'`).Scan(&id, &readAt); err != nil {
		t.Fatal(err)
	}
	if fresh["id"] != id || fresh["updated_at"] != readAt || fresh["note"] != "gọi [đã che]" {
		t.Errorf("fresh = %v, want %s %s", fresh, id, readAt)
	}
	for kind, status := range map[string]string{"redirect": "published", "redirect_release": "draft"} {
		if !r.call("find", map[string]any{"type": kind, "status": status}).IsError {
			t.Errorf("%s accepts status %s", kind, status)
		}
	}
}

func TestReadTheWholeRedirectRelease(t *testing.T) {
	r := startReader(t, "user")
	r.seedDrafts()
	release := func() map[string]any {
		return r.items("get", map[string]any{"type": "redirect_release", "ids": []string{redirect.ReleaseID}})[0]
	}
	first := release()
	rows, _ := json.Marshal(first["drafts"])
	if fmt.Sprint(first["total"]) != "2" || len(fmt.Sprint(first["draft_digest"])) != 64 || strings.Contains(string(rows), r.userID) {
		t.Errorf("release = %v", first)
	}
	for _, want := range []string{
		`"action":"delete","by":"Lan [email ẩn]","current":{"is_active":true,"note":"[đã che] yêu cầu","source":"manual","to_path":"/mcp-doc-moi"},"from_path":"/mcp-doc-cu"`,
		`"mine":true,"note":"gọi [đã che]","to_path":"/mcp-doc-dich","via":"mcp"`,
	} {
		if !strings.Contains(string(rows), want) {
			t.Errorf("want %s in %s", want, rows)
		}
	}
	if again := release(); again["draft_digest"] != first["draft_digest"] {
		t.Error("the digest moves while the draft does not")
	}
	r.gateway.exec(t, "UPDATE redirect_drafts SET note = 'khác' WHERE from_path = '/mcp-doc-nhap'")
	if changed := release(); changed["draft_digest"] == first["draft_digest"] {
		t.Error("the digest misses a changed row")
	}
	r.gateway.exec(t, `INSERT INTO redirect_drafts (from_path, action, to_path, drafted_by, authors)
		SELECT '/mcp-doc-nhieu-' || n, 'upsert', '/', $1, ARRAY[$1::text] FROM generate_series(1, 99) n`, r.userID)
	if many := release(); fmt.Sprint(many["total"]) != "101" || len(many["drafts"].([]any)) != 100 || many["draft_digest"] != nil {
		t.Errorf("101 rows: total %v, digest %v", many["total"], many["draft_digest"])
	}
}

func TestDigestIgnoresKeyOrder(t *testing.T) {
	a, _ := changes.Digest(json.RawMessage(`{"drafts": [{"b": 1, "a": "<"}]}`))
	b, _ := changes.Digest(json.RawMessage(`{"drafts":[{"a":"\u003c","b":1}]}`))
	if a == "" || a != b {
		t.Errorf("%s, %s", a, b)
	}
}
