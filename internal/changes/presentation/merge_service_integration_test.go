//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
)

func TestMergeServiceSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(servicepresentation.ServiceEntity, servicepresentation.ServiceChanges{Repo: servicepresentation.NewServiceStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/dich-vu/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	id := p.apply("service", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Lắp đặt","short_title":"Lắp","title_align":"left","slug":"%s","labels":["a"],"line":"thi-cong",
		"brief_prompts":["diện tích"],"brief_fields":[{"key":"so-phong","label":"Số phòng","kind":"number","unit":"phòng"}],
		"category_ids":["%s"],"description":"tả","content":{"type":"doc"},"images":[{"url":"a.webp","alt":"ảnh"}],
		"meta_title":"seo","meta_description":"mô tả","is_published":true,"order_index":5,"topic_labels":["chu-de:chon-mua"]}`, p.slug, category)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', title, short_title, title_align, slug, labels::text, line, brief_prompts::text, brief_fields::text,
			(SELECT string_agg(category_id::text, ',') FROM service_categories WHERE service_id = s.id), description, content->>'type', images->0->>'alt',
			meta_title, meta_description, is_published, order_index, topic_labels::text) FROM services s WHERE id = $1`, id)
	}
	before := row()

	payload := p.merge("service", id, `{"title":"Mới","labels":null}`)
	wantFields(t, payload, "title", "short_title", "title_align", "slug", "labels", "line", "brief_prompts", "brief_fields", "category_ids",
		"description", "content", "images", "meta_title", "meta_description", "is_published", "order_index", "topic_labels")
	p.apply("service", changes.ActionUpdate, id, payload)
	if want := "Mới" + before[len("Lắp đặt"):]; row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}
}
