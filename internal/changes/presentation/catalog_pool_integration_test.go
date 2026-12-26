//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	attributepresentation "github.com/u-huey/elc-go/internal/attribute/presentation"
	brandpresentation "github.com/u-huey/elc-go/internal/brand/presentation"
	categorypresentation "github.com/u-huey/elc-go/internal/category/presentation"
	"github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	grouppresentation "github.com/u-huey/elc-go/internal/group/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type anyApprover struct{}

func (anyApprover) CanApprove(context.Context, string) (bool, error) { return true, nil }

type pool struct {
	t                *testing.T
	svc              *application.Service
	conn             db.Querier
	writer, approver string
	slug             string
	scalar           func(string, ...any) string
}

func newPool(t *testing.T) pool {
	t.Helper()
	ctx := context.Background()
	conn, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(conn.Close)

	p := pool{t: t, conn: conn, svc: application.NewService(changesinfra.NewStore(conn), anyApprover{}), slug: fmt.Sprintf("it-dot3-%d", time.Now().UnixNano())}
	p.scalar = func(query string, args ...any) (out string) {
		t.Helper()
		if err := conn.QueryRow(ctx, query, args...).Scan(&out); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}
	user := func(name string) string {
		return p.scalar("INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id",
			name+"-"+p.slug+"@example.com")
	}
	p.writer, p.approver = user("writer"), user("approver")
	p.svc.Register(brandpresentation.BrandEntity, brandpresentation.BrandChanges{Repo: brandpresentation.NewBrandStore})
	p.svc.Register(categorypresentation.CategoryEntity, categorypresentation.CategoryChanges{Repo: categorypresentation.NewCategoryStore})
	p.svc.Register(grouppresentation.GroupEntity, grouppresentation.GroupChanges{Repo: grouppresentation.NewGroupStore})
	p.svc.Register(attributepresentation.AttributeEntity, attributepresentation.AttributeChanges{Repo: attributepresentation.NewAttributeStore})

	t.Cleanup(func() {
		like := p.slug + "%"
		for _, q := range []string{
			"DELETE FROM content_changes WHERE requested_by = '" + p.writer + "'",
			"DELETE FROM users WHERE id IN ('" + p.writer + "', '" + p.approver + "')",
			"DELETE FROM categories WHERE slug LIKE '" + like + "'",
			"DELETE FROM group_categories WHERE slug LIKE '" + like + "'",
			"DELETE FROM brands WHERE slug LIKE '" + like + "'",
			"DELETE FROM attribute_definitions WHERE code LIKE '" + like + "'",
			"DELETE FROM redirects WHERE from_path LIKE '/san-pham/" + like + "'",
			"DELETE FROM urls WHERE path LIKE '/san-pham/" + like + "'",
		} {
			_, _ = conn.Exec(ctx, q)
		}
	})
	return p
}

func (p pool) submit(entity string, action changes.Action, id, body string) (*changes.Change, error) {
	var payload json.RawMessage
	if body != "" {
		payload = json.RawMessage(body)
	}
	return p.svc.Submit(context.Background(), application.SubmitInput{EntityType: entity, EntityID: id, Action: action, Payload: payload, Actor: p.writer})
}

func (p pool) send(entity string, action changes.Action, id, body string) *changes.Change {
	p.t.Helper()
	c, err := p.submit(entity, action, id, body)
	if err != nil {
		p.t.Fatalf("submit %s %s: %v", action, entity, err)
	}
	return c
}

func (p pool) approve(c *changes.Change) error {
	_, err := p.svc.Approve(context.Background(), c.ID, p.approver, c.Version)
	return err
}

func (p pool) apply(entity string, action changes.Action, id, body string) *changes.Change {
	p.t.Helper()
	c := p.send(entity, action, id, body)
	if err := p.approve(c); err != nil {
		p.t.Fatalf("approve %s %s: %v", action, entity, err)
	}
	return c
}

func code(err error) string {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func fields(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return out
}

func TestBrandThroughPool(t *testing.T) {
	p := newPool(t)
	created := p.send("brand", changes.ActionCreate, "", fmt.Sprintf(
		`{"name":"%[1]s","slug":"%[1]s","logo_url":"logo.webp","content":{"type":"doc"},"warranty_policy":"12 tháng","junk":1}`, p.slug))
	if n := p.scalar("SELECT count(*) FROM brands WHERE id = $1", created.EntityID); n != "0" {
		t.Fatalf("pending create must not write: %s", n)
	}
	if _, ok := fields(t, created.Payload)["junk"]; ok {
		t.Errorf("unknown key kept: %s", created.Payload)
	}
	if err := p.approve(created); err != nil {
		t.Fatalf("approve: %v", err)
	}
	id := created.EntityID

	row := func() string {
		return p.scalar("SELECT concat_ws('|', slug, logo_url, content->>'type', warranty_policy, deleted_at IS NOT NULL) FROM brands WHERE id = $1", id)
	}
	renamed := p.send("brand", changes.ActionUpdate, id, fmt.Sprintf(`{"slug":"%s-moi","warranty_policy":null}`, p.slug))
	before := fields(t, renamed.Before)
	if before["slug"] != p.slug || before["logo_url"] != "logo.webp" {
		t.Errorf("before: %s", renamed.Before)
	}
	if got := fields(t, renamed.Payload); len(got) != 1 {
		t.Errorf("null means unchanged and must not be shown: %s", renamed.Payload)
	}
	if err := p.approve(renamed); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if want := p.slug + "-moi|logo.webp|doc|12 tháng|f"; row() != want {
		t.Errorf("partial update lost data: want %q got %q", want, row())
	}
	if to := p.scalar("SELECT to_path FROM redirects WHERE from_path = $1", "/san-pham/"+p.slug); to != "/san-pham/"+p.slug+"-moi" {
		t.Errorf("redirect: %s", to)
	}

	if _, err := p.submit("brand", changes.ActionCreate, "", fmt.Sprintf(`{"name":"%s","slug":"khac"}`, p.slug)); code(err) != "CONFLICT" {
		t.Errorf("duplicate name at submit: %v", err)
	}
	p.apply("brand", changes.ActionDelete, id, "")
	if _, err := p.submit("brand", changes.ActionUpdate, id, `{"name":"x"}`); code(err) != "NOT_FOUND" {
		t.Errorf("update deleted: %v", err)
	}
	p.apply("brand", changes.ActionRestore, id, "")
	if want := p.slug + "-moi|logo.webp|doc|12 tháng|f"; row() != want {
		t.Errorf("restore: %q", row())
	}
}

func TestPathTakenKeepsPending(t *testing.T) {
	p := newPool(t)
	c := p.send("category", changes.ActionCreate, "", fmt.Sprintf(`{"name":"A","slug":"%s"}`, p.slug))
	p.apply("brand", changes.ActionCreate, "", fmt.Sprintf(`{"name":"%[1]s","slug":"%[1]s"}`, p.slug))
	if err := p.approve(c); code(err) != "APPLY_FAILED" {
		t.Fatalf("want APPLY_FAILED, got %v", err)
	}
	if got := p.scalar("SELECT status FROM content_changes WHERE id = $1", c.ID); got != "pending" {
		t.Errorf("status: %s", got)
	}
	if n := p.scalar("SELECT count(*) FROM categories WHERE id = $1", c.EntityID); n != "0" {
		t.Errorf("not rolled back: %s", n)
	}
}

func TestGroupDeleteShowsAndCascades(t *testing.T) {
	p := newPool(t)
	group := p.apply("category_group", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Nhóm","slug":"%s-nhom"}`, p.slug)).EntityID
	category := p.apply("category", changes.ActionCreate, "",
		fmt.Sprintf(`{"name":"Danh mục","slug":"%s-dm","group_id":"%s","image_url":"a.webp","is_hidden":true}`, p.slug, group)).EntityID
	projectType := p.scalar("SELECT id FROM project_type LIMIT 1")
	p.scalar("INSERT INTO project_type_category (project_type_id, category_id) VALUES ($1, $2) RETURNING category_id", projectType, category)

	p.apply("category", changes.ActionUpdate, category, `{"name":"Đổi tên"}`)
	kept := p.scalar("SELECT concat_ws('|', group_id, image_url, is_hidden) FROM categories WHERE id = $1", category)
	if kept != group+"|a.webp|t" {
		t.Errorf("partial update lost data: %q", kept)
	}

	stale := p.send("category_group", changes.ActionDelete, group, "")
	children, _ := fields(t, stale.Before)["categories"].([]any)
	if len(children) != 1 {
		t.Fatalf("before must list the categories that go with it: %s", stale.Before)
	}
	later := p.apply("category", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Thêm sau","slug":"%s-sau","group_id":"%s"}`, p.slug, group)).EntityID
	if err := p.approve(stale); code(err) != "BASE_CHANGED" {
		t.Fatalf("want BASE_CHANGED, got %v", err)
	}
	fresh := p.apply("category_group", changes.ActionDelete, group, "")
	if fresh.ID != stale.ID {
		t.Errorf("one open change per entity")
	}
	if n := p.scalar("SELECT count(*) FROM categories WHERE id IN ($1, $2) AND deleted_at IS NOT NULL", category, later); n != "2" {
		t.Errorf("cascade: %s", n)
	}
	p.apply("category_group", changes.ActionRestore, group, "")
}

func TestCreateRevivesTheDeletedRowWithThatSlug(t *testing.T) {
	p := newPool(t)
	for entity, table := range map[string]string{"category": "categories", "category_group": "group_categories"} {
		slug := p.slug + "-" + entity
		body := fmt.Sprintf(`{"name":"Mới","slug":"%s"}`, slug)
		old := p.apply(entity, changes.ActionCreate, "", fmt.Sprintf(`{"name":"Cũ","slug":"%s","image_url":"a.webp","is_hidden":true,"content":{"type":"doc"}}`, slug)).EntityID
		p.apply(entity, changes.ActionDelete, old, "")

		c := p.send(entity, changes.ActionCreate, "", body)
		if c.EntityID != old {
			t.Fatalf("%s: want the deleted row %s, got %s", entity, old, c.EntityID)
		}
		before, payload := fields(t, c.Before), fields(t, c.Payload)
		if before["image_url"] != "a.webp" || before["deleted_at"] == nil {
			t.Errorf("%s before: %s", entity, c.Before)
		}
		for _, key := range []string{"image_url", "is_hidden", "content"} {
			if _, ok := payload[key]; !ok {
				t.Errorf("%s: %s is overwritten, the diff must show it: %s", entity, key, c.Payload)
			}
		}
		if err := p.approve(c); err != nil {
			t.Fatalf("%s: %v", entity, err)
		}
		row := p.scalar("SELECT concat_ws('|', name, image_url IS NULL, is_hidden, content IS NULL, deleted_at IS NULL) FROM "+table+" WHERE id = $1", old)
		if row != "Mới|t|f|t|t" {
			t.Errorf("%s revived: %q", entity, row)
		}
		if status := p.scalar("SELECT status FROM urls WHERE path = $1", "/san-pham/"+slug); status != "live" {
			t.Errorf("%s url: %s", entity, status)
		}
	}
}

func TestReviveTargetFollowsTheSlug(t *testing.T) {
	p := newPool(t)
	create := func(slug string) string { return fmt.Sprintf(`{"name":"N","slug":"%s"}`, slug) }
	deleted := func(slug string) string {
		id := p.apply("category", changes.ActionCreate, "", create(slug)).EntityID
		p.apply("category", changes.ActionDelete, id, "")
		return id
	}

	late := p.send("category", changes.ActionCreate, "", create(p.slug+"-late"))
	appeared := deleted(p.slug + "-late-x")
	p.scalar("UPDATE categories SET slug = $2 WHERE id = $1 RETURNING id", appeared, p.slug+"-late")
	if err := p.approve(late); code(err) != "BASE_CHANGED" {
		t.Fatalf("a deleted row appeared after submit: %v", err)
	}

	old := deleted(p.slug + "-old")
	c := p.send("category", changes.ActionCreate, "", create(p.slug+"-free"))
	edit := func(slug, want string) {
		t.Helper()
		got, err := p.svc.Edit(context.Background(), c.ID, p.writer, c.Version, json.RawMessage(create(slug)))
		if err != nil {
			t.Fatalf("edit to %s: %v", slug, err)
		}
		c = got
		if want != "" && c.EntityID != want {
			t.Fatalf("edit to %s: want %s, got %s", slug, want, c.EntityID)
		}
	}
	edit(p.slug+"-old", old)
	edit(p.slug+"-other", "")
	if c.EntityID == old || len(c.Before) != 0 {
		t.Fatalf("must be a new row again: %s %s", c.EntityID, c.Before)
	}
	if err := p.approve(c); err != nil {
		t.Fatal(err)
	}
}

func TestAttributeThroughPoolCarriesCategories(t *testing.T) {
	p := newPool(t)
	first := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	second := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc-2'")
	id := p.apply("attribute_definition", changes.ActionCreate, "", fmt.Sprintf(
		`{"code":"%s","name":"Độ ồn","data_type":"number","unit":"dB","category_ids":["%s"]}`, p.slug, first)).EntityID

	state := func() string {
		return p.scalar(`SELECT concat_ws('|', unit, (SELECT string_agg(category_id::text, ',' ORDER BY category_id) FROM category_attribute_definitions WHERE attribute_definition_id = d.id))
			FROM attribute_definitions d WHERE id = $1`, id)
	}
	if want := "dB|" + first; state() != want {
		t.Fatalf("create: %q", state())
	}

	renamed := p.apply("attribute_definition", changes.ActionUpdate, id, `{"name":"Độ ồn dàn lạnh","unit":null}`)
	if want := "dB|" + first; state() != want {
		t.Errorf("partial update lost data: %q", state())
	}
	if ids, _ := fields(t, renamed.Before)["category_ids"].([]any); len(ids) != 1 {
		t.Errorf("before: %s", renamed.Before)
	}

	p.apply("attribute_definition", changes.ActionUpdate, id, fmt.Sprintf(`{"category_ids":["%s"]}`, second))
	if want := "dB|" + second; state() != want {
		t.Errorf("replace categories: %q", state())
	}
	p.apply("attribute_definition", changes.ActionUpdate, id, `{"category_ids":[]}`)
	if state() != "dB" {
		t.Errorf("empty list means every category: %q", state())
	}

	if _, err := p.submit("attribute_definition", changes.ActionCreate, "",
		fmt.Sprintf(`{"code":"%s","name":"Trùng","data_type":"text"}`, p.slug)); code(err) != "CONFLICT" {
		t.Errorf("duplicate code: %v", err)
	}
	p.apply("attribute_definition", changes.ActionDelete, id, "")
	p.apply("attribute_definition", changes.ActionRestore, id, "")
}
