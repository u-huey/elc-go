//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	pagepresentation "github.com/u-huey/elc-go/internal/page/presentation"
	productpresentation "github.com/u-huey/elc-go/internal/product/presentation"
)

func newContentPool(t *testing.T) pool {
	p := newPool(t)
	p.svc.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	p.svc.Register(pagepresentation.PageEntity, pagepresentation.PageChanges{Repo: pagepresentation.NewPageStore})
	p.svc.Register(productpresentation.CatalogPageEntity, productpresentation.CatalogPageChanges{Repo: productpresentation.NewCatalogPageStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM news WHERE slug LIKE $1",
			"DELETE FROM pages WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/tin-tuc/' || $1 OR from_path LIKE '/' || $1",
			"DELETE FROM urls WHERE path LIKE '/tin-tuc/' || $1 OR path LIKE '/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	return p
}

func TestNewsThroughPool(t *testing.T) {
	p := newContentPool(t)
	created := p.send("news", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Tin","slug":"%s","content":{"type":"doc"},"excerpt":"tóm","is_published":true,"images":[{"url":"a.webp"}],"junk":1}`, p.slug))
	if n := p.scalar("SELECT count(*) FROM news WHERE id = $1", created.EntityID); n != "0" {
		t.Fatalf("pending create must not write: %s", n)
	}
	if err := p.approve(created); err != nil {
		t.Fatalf("approve: %v", err)
	}
	id := created.EntityID
	row := func() string {
		return p.scalar("SELECT concat_ws('|', slug, excerpt, content->>'type', images->0->>'url', is_published, deleted_at IS NOT NULL) FROM news WHERE id = $1", id)
	}

	renamed := p.apply("news", changes.ActionUpdate, id, fmt.Sprintf(`{"slug":"%s-moi","content":null,"images":null,"excerpt":null}`, p.slug))
	if before := fields(t, renamed.Before); before["slug"] != p.slug || before["excerpt"] != "tóm" {
		t.Errorf("before: %s", renamed.Before)
	}
	if got := fields(t, renamed.Payload); len(got) != 1 {
		t.Errorf("payload: %s", renamed.Payload)
	}
	if want := p.slug + "-moi|tóm|doc|a.webp|t|f"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	if to := p.scalar("SELECT to_path FROM redirects WHERE from_path = $1", "/tin-tuc/"+p.slug); to != "/tin-tuc/"+p.slug+"-moi" {
		t.Errorf("redirect: %s", to)
	}

	p.apply("news", changes.ActionDelete, id, "")
	p.apply("news", changes.ActionRestore, id, "")
	p.apply("news", changes.ActionDelete, id, "")
	revived := p.apply("news", changes.ActionCreate, "", fmt.Sprintf(`{"title":"Lại","slug":"%s-moi"}`, p.slug))
	if revived.EntityID != id || fields(t, revived.Before)["title"] != "Tin" {
		t.Errorf("revive: %s %s", revived.EntityID, revived.Before)
	}
	if _, err := p.submit("news", changes.ActionCreate, "", fmt.Sprintf(`{"title":"Trùng","slug":"%s-moi"}`, p.slug)); code(err) != "CONFLICT" {
		t.Errorf("duplicate slug: %v", err)
	}
}

func TestPageThroughPool(t *testing.T) {
	p := newContentPool(t)
	id := p.apply("page", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Trang","slug":"%s","content":{"type":"doc"},"is_published":true,"meta_title":"seo","order_index":4}`, p.slug)).EntityID
	row := func() string {
		return p.scalar("SELECT concat_ws('|', title, content->>'type', is_published, COALESCE(meta_title, '-'), order_index) FROM pages WHERE id = $1", id)
	}
	p.apply("page", changes.ActionUpdate, id, `{"title":"Mới","content":null}`)
	if want := "Mới|doc|t|seo|4"; row() != want {
		t.Errorf("missing fields lost: want %q got %q", want, row())
	}
	p.apply("page", changes.ActionUpdate, id, `{"meta_title":null,"is_published":false,"order_index":0}`)
	if want := "Mới|doc|f|-|0"; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
	p.apply("page", changes.ActionDelete, id, "")
	if _, err := p.submit("page", changes.ActionUpdate, id, `{"title":"x"}`); code(err) != "NOT_FOUND" {
		t.Errorf("update deleted: %v", err)
	}
	pending := p.send("page", changes.ActionRestore, id, "")
	p.apply("page", changes.ActionCreate, "", fmt.Sprintf(`{"title":"Chiếm","slug":"%s"}`, p.slug))
	if err := p.approve(pending); code(err) != "APPLY_FAILED" {
		t.Errorf("path taken: %v", err)
	}
}

func TestCatalogPageThroughPool(t *testing.T) {
	p := newContentPool(t)
	id := productpresentation.CatalogPageID
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "UPDATE product_catalog_page SET content = NULL, meta_title = NULL, meta_description = NULL")
	})
	p.apply("catalog_page", changes.ActionUpdate, id, `{"content":{"type":"doc"},"meta_title":"a","meta_description":"b"}`)
	change := p.apply("catalog_page", changes.ActionUpdate, id, `{"meta_title":"c","meta_description":null}`)
	if fields(t, change.Before)["meta_title"] != "a" || change.Title == "" {
		t.Errorf("before: %s %q", change.Before, change.Title)
	}
	got := p.scalar("SELECT concat_ws('|', content->>'type', meta_title, COALESCE(meta_description, '-')) FROM product_catalog_page")
	if got != "doc|c|-" {
		t.Errorf("got %q", got)
	}
}
