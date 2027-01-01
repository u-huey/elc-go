//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	"github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	contactpresentation "github.com/u-huey/elc-go/internal/contact/presentation"
)

func TestBranchThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM branches WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/chi-nhanh/' || $1",
			"DELETE FROM urls WHERE path LIKE '/chi-nhanh/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	create := fmt.Sprintf(`{"name":"Kho","slug":"%s","address":"1 A","phone":"090","email":"kho@example.com",
		"maps_url":"https://maps.google.com/x","maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>",
		"province_name":"HCM","ward_name":"Gò Vấp","description":{"type":"doc"},"images":[{"url":"a.webp"}],"is_published":true,"order_index":3}`, p.slug)
	created := p.send("branch", changes.ActionCreate, "", create)
	if n := p.scalar("SELECT count(*) FROM branches WHERE id = $1", created.EntityID); n != "0" {
		t.Fatalf("pending create must not write: %s", n)
	}
	if err := p.approve(created); err != nil {
		t.Fatalf("approve: %v", err)
	}
	id := created.EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, slug, province_name, ward_name, description->>'type', images->0->>'url',
			is_published, order_index) FROM branches WHERE id = $1`, id)
	}

	updated := p.apply("branch", changes.ActionUpdate, id, `{"name":"Kho mới","description":null,"images":null,"ward_name":null}`)
	if want := "Kho mới|" + p.slug + "|HCM|Gò Vấp|doc|a.webp|t|3"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	before := fields(t, updated.Before)
	if before["name"] != "Kho" || before["address"] != "1 A" || updated.Title != "Kho mới" {
		t.Errorf("before: %s %q", updated.Before, updated.Title)
	}
	if got := fields(t, updated.Payload); len(got) != 1 {
		t.Errorf("payload: %s", updated.Payload)
	}

	stale := p.send("branch", changes.ActionUpdate, id, `{"phone":"091"}`)
	p.scalar("UPDATE branches SET order_index = 9, updated_at = now() WHERE id = $1 RETURNING id", id)
	if err := p.approve(stale); code(err) != "BASE_CHANGED" {
		t.Errorf("want BASE_CHANGED, got %v", err)
	}
	if _, err := p.submit("branch", changes.ActionUpdate, id, `{"description":"<p>x</p>"}`); code(err) != "VALIDATION_ERROR" {
		t.Errorf("string description: %v", err)
	}
	if _, err := p.submit("branch", changes.ActionCreate, "", create); code(err) != "CONFLICT" {
		t.Errorf("duplicate slug: %v", err)
	}
	p.apply("branch", changes.ActionDelete, id, "")
	if n := p.scalar("SELECT count(*) FROM branches WHERE id = $1", id); n != "0" {
		t.Errorf("not deleted: %s", n)
	}
}

func TestBranchWithoutDescription(t *testing.T) {
	p := newPool(t)
	p.svc.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM branches WHERE slug LIKE $1", p.slug+"%")
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM urls WHERE path LIKE '/chi-nhanh/' || $1", p.slug+"%")
	})
	id := p.apply("branch", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Kho","slug":"%s","address":"1 A","phone":"090","email":"kho@example.com",
		"maps_url":"https://maps.google.com/x","maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>"}`, p.slug)).EntityID
	if got := p.scalar("SELECT description::text FROM branches WHERE id = $1", id); got != "{}" {
		t.Errorf("description: %q", got)
	}
}

func TestContactThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(contactpresentation.ContactEntity, contactpresentation.ContactChanges{Repo: contactpresentation.NewContactStore})
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM contacts WHERE value LIKE $1", p.slug+"%")
	})
	created := p.send("contact", changes.ActionCreate, "",
		fmt.Sprintf(`{"type":"phone","label":"Bán hàng","value":"%s","is_active":true,"order_index":2,"junk":1}`, p.slug))
	if n := p.scalar("SELECT count(*) FROM contacts WHERE id = $1", created.EntityID); n != "0" {
		t.Fatalf("pending create must not write: %s", n)
	}
	if err := p.approve(created); err != nil {
		t.Fatalf("approve: %v", err)
	}
	id := created.EntityID
	row := func() string {
		return p.scalar("SELECT concat_ws('|', type, label, is_active, order_index) FROM contacts WHERE id = $1", id)
	}
	updated := p.apply("contact", changes.ActionUpdate, id, `{"order_index":5}`)
	if want := "phone|Bán hàng|t|5"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	if fields(t, updated.Before)["value"] != p.slug || updated.Title != "Bán hàng" {
		t.Errorf("before: %s %q", updated.Before, updated.Title)
	}
	if _, err := p.submit("contact", changes.ActionUpdate, id, `{"value":""}`); code(err) != "VALIDATION_ERROR" {
		t.Errorf("empty value at submit: %v", err)
	}
	readAt, err := time.Parse(time.RFC3339Nano, p.scalar(`SELECT to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') FROM contacts WHERE id = $1`, id))
	if err != nil {
		t.Fatal(err)
	}
	guarded := func(expected time.Time) error {
		_, err := p.svc.Submit(context.Background(), application.SubmitInput{EntityType: "contact", EntityID: id, Action: changes.ActionUpdate,
			Payload: json.RawMessage(`{"order_index":6}`), Actor: p.writer, Guard: &application.Guard{ExpectedUpdatedAt: expected}})
		return err
	}
	beforeEdit, err := time.Parse(time.RFC3339Nano, fields(t, updated.Before)["updated_at"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if err := guarded(beforeEdit); code(err) != "BASE_CHANGED" {
		t.Errorf("a read from before the last edit: %v", err)
	}
	if err := guarded(readAt); err != nil {
		t.Errorf("a fresh read: %v", err)
	}
	p.apply("contact", changes.ActionDelete, id, "")
	if n := p.scalar("SELECT count(*) FROM contacts WHERE id = $1", id); n != "0" {
		t.Errorf("not deleted: %s", n)
	}
}
