//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
	hppagepresentation "github.com/u-huey/elc-go/internal/hp-page/presentation"
)

func TestHpPageThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(hppagepresentation.HpPageEntity, hppagepresentation.HpPageChanges{Repo: hppagepresentation.NewHpPageStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM hp_pages WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/san-pham/' || $1",
			"DELETE FROM urls WHERE path LIKE '/san-pham/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")
	id := p.apply("hp_page", changes.ActionCreate, "", fmt.Sprintf(
		`{"name":"1 HP","slug":"%s","content":{"type":"doc"},"attribute_code":"phan_khuc_hp","attribute_values":["1 HP"],"category_ids":[],"brand_ids":["%s"]}`, p.slug, brand)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, content->>'type', COALESCE(attribute_code, '-'),
			COALESCE(array_to_string(attribute_values, ','), ''), COALESCE(cardinality(brand_ids), 0)) FROM hp_pages WHERE id = $1`, id)
	}

	p.apply("hp_page", changes.ActionUpdate, id, `{"name":"Một ngựa","content":null}`)
	if want := "Một ngựa|doc|phan_khuc_hp|1 HP|1"; row() != want {
		t.Errorf("missing filters lost: want %q got %q", want, row())
	}
	cleared := p.apply("hp_page", changes.ActionUpdate, id, `{"attribute_code":null,"attribute_values":[]}`)
	if want := "Một ngựa|doc|-||1"; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
	if fields(t, cleared.Before)["attribute_code"] != "phan_khuc_hp" {
		t.Errorf("before: %s", cleared.Before)
	}
	if _, err := p.submit("hp_page", changes.ActionUpdate, id, `{"brand_ids":[]}`); code(err) != "VALIDATION_ERROR" {
		t.Errorf("no filter left: %v", err)
	}
	p.apply("hp_page", changes.ActionDelete, id, "")
	p.apply("hp_page", changes.ActionRestore, id, "")
	if want := "Một ngựa|doc|-||1"; row() != want {
		t.Errorf("restore: %q", row())
	}
}

func TestFAQThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(faqpresentation.FAQEntity, faqpresentation.FAQChanges{Repo: faqpresentation.NewFAQStore})
	owner := p.scalar("SELECT id FROM products WHERE slug = 'seed-san-pham'")
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM faqs WHERE question LIKE $1", p.slug+"%")
	})
	created := p.send("faq", changes.ActionCreate, "", fmt.Sprintf(
		`{"owner_type":"product","owner_id":"%s","question":"%s?","answer":"Có","is_published":true,"order_index":2}`, owner, p.slug))
	if n := p.scalar("SELECT count(*) FROM faqs WHERE id = $1", created.EntityID); n != "0" {
		t.Fatalf("pending create must not write: %s", n)
	}
	if err := p.approve(created); err != nil {
		t.Fatalf("approve: %v", err)
	}
	id := created.EntityID
	p.apply("faq", changes.ActionUpdate, id, `{"answer":"Không","question":null}`)
	got := p.scalar("SELECT concat_ws('|', question, answer, is_published, order_index) FROM faqs WHERE id = $1", id)
	if want := p.slug + "?|Không|t|2"; got != want {
		t.Errorf("partial update: want %q got %q", want, got)
	}
	deleted := p.apply("faq", changes.ActionDelete, id, "")
	if before := fields(t, deleted.Before); before["owner_id"] != owner || deleted.Title != p.slug+"?" {
		t.Errorf("before: %s %q", deleted.Before, deleted.Title)
	}
	if n := p.scalar("SELECT count(*) FROM faqs WHERE id = $1", id); n != "0" {
		t.Errorf("not deleted: %s", n)
	}
}
