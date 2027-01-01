//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

func newProjectPool(t *testing.T) pool {
	p := newPool(t)
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	p.svc.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/du-an/' || $1 OR path LIKE '/dich-vu/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	return p
}

func TestMergeProjectSendsTheWholeCurrentVersion(t *testing.T) {
	p := newProjectPool(t)
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	service := p.scalar("INSERT INTO services (title, slug) VALUES ('S', $1) RETURNING id", p.slug+"-dv")
	projectType := p.apply("project_type", changes.ActionCreate, "", fmt.Sprintf(`{"name":"L","slug":"%s-l"}`, p.slug)).EntityID
	id := p.apply("project", changes.ActionCreate, "", fmt.Sprintf(`{"title":"Dự án","short_title":"DA","title_align":"left","slug":"%s","description":{"type":"doc"},
		"images":[{"url":"a.webp","alt":"ảnh"}],"is_featured":true,"meta_title":"seo","meta_description":"mô tả","order_index":3,"project_type_id":"%s",
		"service_ids":["%s"],"categories":[{"category_id":"%s","condition":"used"}],"client_name":"K","location":"Q1","completed_at":"2026-01-02T00:00:00Z",
		"testimonial_quote":"tốt","testimonial_author":"A","topic_labels":["chu-de:chon-mua"],
		"facts":{"province":"HCM","ward":"Gò Vấp","client_kind":"person","client_consent_at":"2026-01-03T00:00:00Z","client_consent_note":"Zalo","indoor_units":4,"capacity_hp":2.5}}`,
		p.slug, projectType, service, category)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', title, ward, short_title, title_align, slug, description::text, images::text, is_featured, is_published, meta_title, meta_description,
			order_index, project_type_id, client_name, location, completed_at, testimonial_quote, testimonial_author, topic_labels::text, province, client_kind,
			client_consent_at, client_consent_note, indoor_units, capacity_hp, brands::text,
			(SELECT string_agg(category_id || ':' || condition, ',') FROM project_category WHERE project_id = p.id),
			(SELECT string_agg(service_id::text, ',') FROM project_service WHERE project_id = p.id)) FROM projects p WHERE id = $1`, id)
	}
	before := row()

	payload := p.merge("project", id, `{"title":"Mới","facts":{"ward":"Tân Bình"}}`)
	wantFields(t, payload, "title", "short_title", "title_align", "slug", "description", "images", "is_featured", "is_published", "meta_title",
		"meta_description", "order_index", "project_type_id", "service_ids", "categories", "client_name", "location", "completed_at",
		"testimonial_quote", "testimonial_author", "facts", "topic_labels")
	p.apply("project", changes.ActionUpdate, id, payload)
	if want := "Mới|Tân Bình" + strings.TrimPrefix(before, "Dự án|Gò Vấp"); row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}

	p.apply("project", changes.ActionUpdate, id, p.merge("project", id, `{"completed_at":null,"facts":{"indoor_units":null}}`))
	got := p.scalar("SELECT concat_ws('|', completed_at IS NULL, indoor_units IS NULL, capacity_hp, client_consent_note) FROM projects WHERE id = $1", id)
	if got != "t|t|2.5|Zalo" {
		t.Errorf("explicit clear: %q", got)
	}
	if _, err := p.svc.Merge("project", changes.ActionUpdate, json.RawMessage(`{"order_index":1}`), json.RawMessage(`{"facts":{"ward":"x"}}`)); code(err) != "VALIDATION_ERROR" {
		t.Errorf("a base without facts would wipe the other facts: %v", err)
	}
}

func TestMergeProjectTypeSendsTheWholeCurrentVersion(t *testing.T) {
	p := newProjectPool(t)
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	row := func(id string) string {
		return p.scalar(`SELECT concat_ws('|', name, slug, COALESCE(image, '-'), COALESCE(meta_title, '-'), COALESCE(meta_description, '-'), is_featured, order_index,
			COALESCE(content::text, '-'), (SELECT string_agg(category_id::text, ',') FROM project_type_category WHERE project_type_id = t.id))
			FROM project_type t WHERE id = $1`, id)
	}
	for name, extra := range map[string]string{
		"day":   fmt.Sprintf(`,"image":"a.webp","meta_title":"seo","meta_description":"mô tả","is_featured":true,"order_index":4,"content":{"type":"doc"},"category_ids":["%s"]`, category),
		"trong": "",
	} {
		id := p.apply("project_type", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Loại","slug":"%s-%s"%s}`, p.slug, name, extra)).EntityID
		before := row(id)
		payload := p.merge("project_type", id, `{"name":"Mới"}`)
		if name == "day" {
			wantFields(t, payload, "name", "slug", "image", "meta_title", "meta_description", "is_featured", "order_index", "content", "category_ids")
		}
		p.apply("project_type", changes.ActionUpdate, id, payload)
		if want := "Mới" + strings.TrimPrefix(before, "Loại"); row(id) != want {
			t.Errorf("%s:\nwant %q\ngot  %q", name, want, row(id))
		}
	}
}
