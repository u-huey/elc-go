//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	redirectapplication "github.com/u-huey/elc-go/internal/redirect/application"
	redirectdomain "github.com/u-huey/elc-go/internal/redirect/domain"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func newRedirectPool(t *testing.T) (pool, string, func(actor, path, to string)) {
	p := newPool(t)
	p.svc.Register(redirectpresentation.ReleaseEntity, redirectpresentation.ReleaseChanges{Repo: redirectpresentation.NewReleaseStore})
	p.svc.Register(redirectpresentation.URLDecisionEntity, redirectpresentation.URLDecisionChanges{Repo: redirectpresentation.NewURLStore})
	other := p.scalar("INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id", "other-"+p.slug+"@example.com")
	clean := func() {
		for _, q := range []string{
			"DELETE FROM redirect_drafts",
			"DELETE FROM redirects WHERE from_path LIKE '/it-dot%'",
			"DELETE FROM urls WHERE path LIKE '/it-dot%'",
			"DELETE FROM redirect_history WHERE from_path LIKE '/it-dot%'",
			"DELETE FROM redirect_versions v WHERE NOT EXISTS (SELECT 1 FROM redirect_history h WHERE h.version_id = v.id)",
		} {
			if _, err := p.conn.Exec(context.Background(), q); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(func() {
		clean()
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM content_changes WHERE requested_by = $1", p.writer)
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM users WHERE id = $1", other)
	})
	draft := func(actor, path, to string) {
		t.Helper()
		repo := redirectpresentation.NewReleaseStore(p.conn)
		if _, err := redirectapplication.DraftCreate(context.Background(), repo, actor, redirectdomain.CreateRedirectInput{FromPath: path, ToPath: to}); err != nil {
			t.Fatalf("draft %s: %v", path, err)
		}
	}
	return p, other, draft
}

func TestRedirectReleaseThroughPool(t *testing.T) {
	ctx := context.Background()
	p, other, draft := newRedirectPool(t)
	path := "/" + p.slug
	publish := func() (*changes.Change, error) {
		return p.submit("redirect_release", changes.ActionUpdate, redirectpresentation.ReleaseID, `{"note":"đợt 5"}`)
	}
	state := func() string {
		return p.scalar(`SELECT concat_ws('|', (SELECT count(*) FROM redirects WHERE from_path = $1),
			(SELECT count(*) FROM redirect_drafts)) `, path)
	}

	if _, err := publish(); code(err) != "VALIDATION_ERROR" {
		t.Fatalf("empty draft: %v", err)
	}
	draft(other, path, "/")
	c, err := publish()
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if state() != "0|1" {
		t.Fatalf("pending publish must not write: %s", state())
	}
	rows, _ := fields(t, c.Before)["drafts"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["to_path"] != "/" {
		t.Errorf("before: %s", c.Before)
	}
	for who, actor := range map[string]string{"submitter": p.writer, "drafter": other} {
		if _, err := p.svc.Approve(ctx, c.ID, actor, c.Version); code(err) != "SELF_APPROVAL" {
			t.Errorf("%s: %v", who, err)
		}
	}

	draft(p.approver, path+"-hai", "/")
	if err := p.approve(c); code(err) != "BASE_CHANGED" {
		t.Fatalf("draft changed after submit: %v", err)
	}
	c, err = p.svc.Edit(ctx, c.ID, p.writer, c.Version, json.RawMessage(`{"note":"đợt 5"}`))
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if err := p.approve(c); code(err) != "SELF_APPROVAL" {
		t.Errorf("a later drafter is an author too: %v", err)
	}
	third := p.scalar("INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id", "third-"+p.slug+"@example.com")
	t.Cleanup(func() { _, _ = p.conn.Exec(context.Background(), "DELETE FROM users WHERE id = $1", third) })
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM content_changes WHERE decided_by = $1", third)
	})
	if _, err := p.svc.Approve(ctx, c.ID, third, c.Version); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if state() != "1|0" {
		t.Errorf("published: %s", state())
	}
	got := p.scalar(`SELECT concat_ws('|', v.published_by, v.note, h.actor) FROM redirect_history h
		JOIN redirect_versions v ON v.id = h.version_id WHERE h.from_path = $1`, path)
	if want := third + "|đợt 5|" + third; got != want {
		t.Errorf("version: want %q got %q", want, got)
	}
}

func TestRedirectDraftKeepsEveryAuthor(t *testing.T) {
	ctx := context.Background()
	p, other, draft := newRedirectPool(t)
	path := "/" + p.slug
	draft(other, path, "/")
	store := redirectpresentation.NewReleaseStore(p.conn)
	if err := store.PutDraft(ctx, &redirectdomain.Draft{FromPath: path, Action: redirectdomain.DraftUpsert, ToPath: "/lien-he", IsActive: true, DraftedBy: p.approver}); err != nil {
		t.Fatal(err)
	}
	c := p.send("redirect_release", changes.ActionUpdate, redirectpresentation.ReleaseID, `{}`)
	for who, actor := range map[string]string{"first drafter": other, "last drafter": p.approver} {
		if _, err := p.svc.Approve(ctx, c.ID, actor, c.Version); code(err) != "SELF_APPROVAL" {
			t.Errorf("%s: %v", who, err)
		}
	}
}

func TestRedirectDraftShowsItWentThroughMCP(t *testing.T) {
	ctx := context.Background()
	p, other, draft := newRedirectPool(t)
	store := redirectpresentation.NewReleaseStore(p.conn)
	path := "/" + p.slug
	draft(other, path, "/")
	draft(other, path+"-admin", "/")
	before := p.send("redirect_release", changes.ActionUpdate, redirectpresentation.ReleaseID, `{}`).Before
	if strings.Contains(string(before), `"via"`) {
		t.Fatalf("a draft from the admin site must not change the snapshot: %s", before)
	}
	p.scalar("UPDATE redirect_drafts SET via = 'mcp' WHERE from_path = $1 RETURNING via", path)
	draft(other, path, "/lien-he")
	drafts, err := store.ListDrafts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	via := map[string]string{}
	for _, d := range drafts {
		via[d.FromPath] = d.Via
	}
	if via[path] != "mcp" || via[path+"-admin"] != "admin" {
		t.Errorf("drafts: %v", via)
	}
	snapshot, err := redirectpresentation.ReleaseChanges{Repo: redirectpresentation.NewReleaseStore}.Snapshot(ctx, p.conn, redirectpresentation.ReleaseID)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(snapshot.Data), `"via":"mcp"`); got != 1 || strings.Count(string(snapshot.Data), `"via"`) != 1 {
		t.Errorf("snapshot: %s", snapshot.Data)
	}
}

func TestURLDecisionThroughPool(t *testing.T) {
	ctx := context.Background()
	p, _, _ := newRedirectPool(t)
	path := "/" + p.slug + "-url"
	p.scalar("INSERT INTO urls (path, status) VALUES ($1, 'undecided') RETURNING path", path)
	id := redirectpresentation.URLDecisionID(path)
	status := func() string {
		return p.scalar("SELECT concat_ws('|', status, keep_gone, note) FROM urls WHERE path = $1", path)
	}
	body := fmt.Sprintf(`{"path":"%s","decision":"gone","note":"bỏ"}`, path)
	c := p.send("url_decision", changes.ActionUpdate, id, body)
	if status() != "undecided|f|" || c.Title != path || fields(t, c.Before)["status"] != "undecided" {
		t.Fatalf("pending: %s %q %s", status(), c.Title, c.Before)
	}
	if _, err := p.svc.Edit(ctx, c.ID, p.writer, c.Version, json.RawMessage(`{"path":"/khac","decision":"gone"}`)); code(err) != "VALIDATION_ERROR" {
		t.Errorf("another path: %v", err)
	}
	if err := p.approve(c); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if status() != "gone|t|bỏ" {
		t.Errorf("approved: %s", status())
	}
	if _, err := p.submit("url_decision", changes.ActionUpdate, id, body); code(err) != "VALIDATION_ERROR" {
		t.Errorf("already gone: %v", err)
	}
	if _, err := p.submit("url_decision", changes.ActionUpdate, redirectpresentation.URLDecisionID("/it-dot-khong-co"),
		`{"path":"/it-dot-khong-co","decision":"gone"}`); code(err) != "NOT_FOUND" {
		t.Errorf("unknown path: %v", err)
	}
}
