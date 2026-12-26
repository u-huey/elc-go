//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

func TestProjectThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/du-an/' || $1 OR from_path LIKE '/dich-vu/' || $1",
			"DELETE FROM urls WHERE path LIKE '/du-an/' || $1 OR path LIKE '/dich-vu/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	second := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc-2'")
	service := p.scalar("INSERT INTO services (title, slug) VALUES ('S', $1) RETURNING id", p.slug+"-dv")

	if _, err := p.submit("project", changes.ActionCreate, "", fmt.Sprintf(`{"title":"A","slug":"%s","is_published":true}`, p.slug)); code(err) != "VALIDATION_ERROR" {
		t.Errorf("publish gate at submit: %v", err)
	}
	create := fmt.Sprintf(`{"title":"Dự án","slug":"%s","description":{"type":"doc"},"client_name":"K","service_ids":["%s"],
		"categories":[{"category_id":"%s","condition":"used"},{"category_id":"%s","condition":"new"}],"facts":{"province":"HCM"}}`, p.slug, service, second, category)
	id := p.apply("project", changes.ActionCreate, "", create).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', title, description->>'type', client_name, province, is_published, is_featured, order_index,
			(SELECT count(*) FROM project_category WHERE project_id = p.id), (SELECT count(*) FROM project_service WHERE project_id = p.id),
			deleted_at IS NOT NULL) FROM projects p WHERE id = $1`, id)
	}
	updated := p.apply("project", changes.ActionUpdate, id, `{"title":"Mới","description":null,"facts":null,"categories":null,"service_ids":null}`)
	if want := "Mới|doc|K|HCM|f|f|0|2|1|f"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	before := fields(t, updated.Before)
	if fmt.Sprint(before["service_ids"]) != "["+service+"]" || len(before["categories"].([]any)) != 2 || before["project_type"] != nil {
		t.Errorf("before: %s", updated.Before)
	}
	p.apply("project", changes.ActionUpdate, id, `{"is_featured":true,"order_index":7}`)
	if _, err := p.submit("project", changes.ActionUpdate, id, `{"is_published":true}`); code(err) != "VALIDATION_ERROR" {
		t.Errorf("publish gate on update: %v", err)
	}
	p.apply("project", changes.ActionUpdate, id, `{"categories":[],"service_ids":[]}`)
	if want := "Mới|doc|K|HCM|f|t|7|0|0|f"; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
	p.apply("project", changes.ActionDelete, id, "")
	p.apply("project", changes.ActionRestore, id, "")
	p.apply("project", changes.ActionDelete, id, "")
	revived := p.apply("project", changes.ActionCreate, "", create)
	if revived.EntityID != id || row() != "Dự án|doc|K|HCM|f|f|0|2|1|f" {
		t.Errorf("revive: %s %q", revived.EntityID, row())
	}
}
