//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
)

func (p pool) mergeCurrent(entity, id, patch string) (json.RawMessage, error) {
	current, err := p.svc.Current(context.Background(), entity, id)
	if err != nil {
		return nil, err
	}
	return p.svc.Merge(entity, changes.ActionUpdate, current.Data, json.RawMessage(patch))
}

func (p pool) merge(entity, id, patch string) string {
	p.t.Helper()
	payload, err := p.mergeCurrent(entity, id, patch)
	if err != nil {
		p.t.Fatalf("merge %s: %v", entity, err)
	}
	return string(payload)
}

func wantFields(t *testing.T, payload string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(fields(t, json.RawMessage(payload)))); !slices.Equal(got, want) {
		t.Errorf("payload fields:\nwant %v\ngot  %v", want, got)
	}
}

func TestMergeNewsSendsTheWholeCurrentVersion(t *testing.T) {
	p := newContentPool(t)
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	id := p.apply("news", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Tin","short_title":"Ngắn","title_align":"left","slug":"%s","content":{"type":"doc"},"excerpt":"tóm","is_published":true,
		"images":[{"url":"a.webp","alt":"ảnh"}],"category_id":"%s","meta_title":"seo","meta_description":"mô tả","order_index":3,"topic_labels":["chu-de:chon-mua"]}`, p.slug, category)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', title, short_title, title_align, slug, content->>'type', excerpt, is_published, images->0->>'alt',
			COALESCE(category_id::text, '-'), meta_title, meta_description, order_index, topic_labels::text) FROM news WHERE id = $1`, id)
	}
	before := row()

	payload := p.merge("news", id, `{"title":"Mới","meta_title":null}`)
	wantFields(t, payload, "title", "short_title", "title_align", "slug", "content", "excerpt", "is_published", "images",
		"category_id", "meta_title", "meta_description", "order_index", "topic_labels")
	p.apply("news", changes.ActionUpdate, id, payload)
	if want := "Mới" + before[len("Tin"):]; row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}

	cleared := p.merge("news", id, `{"category_id":null}`)
	onTop, err := p.svc.Merge("news", changes.ActionUpdate, json.RawMessage(cleared), json.RawMessage(`{"excerpt":"khác"}`))
	if err != nil {
		t.Fatal(err)
	}
	p.apply("news", changes.ActionUpdate, id, string(onTop))
	got := p.scalar("SELECT concat_ws('|', title, excerpt, COALESCE(category_id::text, '-')) FROM news WHERE id = $1", id)
	if want := "Mới|khác|-"; got != want {
		t.Errorf("second patch lost the first: want %q got %q", want, got)
	}
}

func TestMergeKeepsAnOpenCreateAndRejectsBadInput(t *testing.T) {
	p := newContentPool(t)
	open := p.send("news", changes.ActionCreate, "", fmt.Sprintf(`{"title":"Tin","slug":"%s","is_published":true}`, p.slug))
	merged, err := p.svc.Merge("news", changes.ActionCreate, open.Payload, json.RawMessage(`{"excerpt":"tóm"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := fields(t, merged); got["title"] != "Tin" || got["is_published"] != true || got["excerpt"] != "tóm" {
		t.Errorf("open create lost fields: %s", merged)
	}
	if err := p.approve(open); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ entity, id, patch, code string }{
		"sai kiểu":     {"news", open.EntityID, `{"title":1}`, "VALIDATION_ERROR"},
		"không có mục": {"news", "00000000-0000-4000-8000-000000000000", `{}`, "NOT_FOUND"},
		"id sai":       {"news", "abc", `{}`, "VALIDATION_ERROR"},
	} {
		if _, err := p.mergeCurrent(c.entity, c.id, c.patch); code(err) != c.code {
			t.Errorf("%s: want %s got %v", name, c.code, err)
		}
	}
	p.svc.Register(faqpresentation.FAQOrderEntity, faqpresentation.FAQOrderChanges{Repo: faqpresentation.NewFAQStore})
	if _, err := p.svc.Merge("faq_order", changes.ActionUpdate, nil, json.RawMessage(`{}`)); code(err) != "VALIDATION_ERROR" {
		t.Errorf("loại chưa gộp: got %v", err)
	}
}
