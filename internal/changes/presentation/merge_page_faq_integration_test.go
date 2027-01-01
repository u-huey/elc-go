//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	faqapplication "github.com/u-huey/elc-go/internal/faq/application"
	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
)

func TestMergePageSendsTheWholeCurrentVersion(t *testing.T) {
	p := newContentPool(t)
	id := p.apply("page", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Trang","short_title":"Ngắn","title_align":"left","slug":"%s","content":{"type":"doc"},"is_published":true,
		"meta_title":"seo","meta_description":"mô tả","order_index":4}`, p.slug)).EntityID
	payload := p.merge("page", id, `{"title":"Mới","meta_title":null}`)
	wantFields(t, payload, "title", "short_title", "title_align", "slug", "content", "is_published",
		"meta_title", "meta_description", "order_index")
	p.apply("page", changes.ActionUpdate, id, payload)
	got := p.scalar(`SELECT concat_ws('|', title, short_title, title_align, slug, content->>'type', is_published,
		COALESCE(meta_title, '-'), meta_description, order_index) FROM pages WHERE id = $1`, id)
	if want := "Mới|Ngắn|left|" + p.slug + "|doc|t|-|mô tả|4"; got != want {
		t.Errorf("want %q\ngot  %q", want, got)
	}
}

func TestMergeFAQSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(faqpresentation.FAQEntity, faqpresentation.FAQChanges{Repo: faqpresentation.NewFAQStore})
	p.svc.Register(faqpresentation.FAQOrderEntity, faqpresentation.FAQOrderChanges{Repo: faqpresentation.NewFAQStore})
	owner := p.scalar("SELECT gen_random_uuid()")
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM faqs WHERE owner_id = $1", owner)
	})
	add := func(question string, index int) string {
		return p.apply("faq", changes.ActionCreate, "", fmt.Sprintf(
			`{"owner_type":"product","owner_id":"%s","question":"%s","answer":"Có","is_published":true,"order_index":%d}`, owner, question, index)).EntityID
	}
	a, b := add("A?", 0), add("B?", 1)
	payload := p.merge("faq", b, `{"answer":"Không"}`)
	wantFields(t, payload, "question", "answer", "order_index", "is_published")
	p.apply("faq", changes.ActionUpdate, b, payload)

	order, err := json.Marshal(faqapplication.FAQOrderRequest{OwnerType: "product", IDs: []string{b, a}})
	if err != nil {
		t.Fatal(err)
	}
	p.apply("faq_order", changes.ActionUpdate, owner, string(order))
	got := p.scalar("SELECT string_agg(concat_ws('|', question, answer, is_published), ' ' ORDER BY order_index) FROM faqs WHERE owner_id = $1", owner)
	if want := "B?|Không|t A?|Có|t"; got != want {
		t.Errorf("want %q got %q", want, got)
	}
}
