//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
)

func TestServiceThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(servicepresentation.ServiceEntity, servicepresentation.ServiceChanges{Repo: servicepresentation.NewServiceStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/dich-vu/' || $1",
			"DELETE FROM urls WHERE path LIKE '/dich-vu/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	if _, err := p.submit("service", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"A","slug":"%s","category_ids":["00000000-0000-4000-8000-000000000000"]}`, p.slug)); code(err) != "CONFLICT" {
		t.Errorf("unknown category at submit: %v", err)
	}
	id := p.apply("service", changes.ActionCreate, "", fmt.Sprintf(
		`{"title":"Dịch vụ","slug":"%s","labels":["a"],"content":{"type":"doc"},"is_published":true,"category_ids":["%s"],"brief_prompts":["diện tích"]}`, p.slug, category)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', title, content->>'type', array_to_string(labels, ','), is_published,
			(SELECT count(*) FROM service_categories WHERE service_id = s.id), cardinality(brief_prompts)) FROM services s WHERE id = $1`, id)
	}
	updated := p.apply("service", changes.ActionUpdate, id, `{"title":"Mới","content":null,"labels":null,"category_ids":null}`)
	if want := "Mới|doc|a|t|1|1"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	if got := fields(t, updated.Before)["category_ids"]; fmt.Sprint(got) != "["+category+"]" {
		t.Errorf("before: %s", updated.Before)
	}
	p.apply("service", changes.ActionUpdate, id, `{"category_ids":[],"brief_prompts":[]}`)
	if want := "Mới|doc|a|t|0|0"; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
	p.apply("service", changes.ActionDelete, id, "")
	p.apply("service", changes.ActionRestore, id, "")
	if want := "Mới|doc|a|t|0|0"; row() != want {
		t.Errorf("restore: %q", row())
	}
}

func TestProjectTypeThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM redirects WHERE from_path LIKE '/du-an/' || $1",
			"DELETE FROM urls WHERE path LIKE '/du-an/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, p.slug+"%")
		}
	})
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	create := fmt.Sprintf(`{"name":"Loại","slug":"%s","content":{"type":"doc"},"order_index":3,"category_ids":["%s"]}`, p.slug, category)
	id := p.apply("project_type", changes.ActionCreate, "", create).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, content->>'type', order_index,
			(SELECT count(*) FROM project_type_category WHERE project_type_id = t.id), deleted_at IS NOT NULL) FROM project_type t WHERE id = $1`, id)
	}
	p.apply("project_type", changes.ActionUpdate, id, `{"name":"Mới","content":null,"category_ids":null}`)
	if want := "Mới|doc|3|1|f"; row() != want {
		t.Errorf("partial update: want %q got %q", want, row())
	}
	project := p.scalar("INSERT INTO projects (title, slug, project_type_id) VALUES ('P', $1, $2) RETURNING id", p.slug+"-da", id)
	deleted := p.apply("project_type", changes.ActionDelete, id, "")
	before := fields(t, deleted.Before)
	if fmt.Sprint(before["project_ids"]) != "["+project+"]" || fmt.Sprint(before["category_ids"]) != "["+category+"]" {
		t.Errorf("before: %s", deleted.Before)
	}
	if got := p.scalar("SELECT concat_ws('|', project_type_id IS NULL) FROM projects WHERE id = $1", project); got != "t" {
		t.Errorf("cascade: %s", got)
	}
	if want := "Mới|doc|3|0|t"; row() != want {
		t.Errorf("delete: %q", row())
	}
	revived := p.apply("project_type", changes.ActionCreate, "", create)
	if revived.EntityID != id || row() != "Loại|doc|3|1|f" {
		t.Errorf("revive: %s %q", revived.EntityID, row())
	}
}
