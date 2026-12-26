//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

func TestReviveShowsEveryOverwrittenField(t *testing.T) {
	p := newPool(t)
	p.svc.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	p.svc.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	like := p.slug + "%"
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM news WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/du-an/' || $1 OR path LIKE '/tin-tuc/' || $1 OR path LIKE '/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, like)
		}
	})

	group := p.apply("category_group", changes.ActionCreate, "", fmt.Sprintf(`{"name":"G","slug":"%s-g"}`, p.slug)).EntityID
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	projectType := p.apply("project_type", changes.ActionCreate, "", fmt.Sprintf(`{"name":"L","slug":"%s"}`, p.slug)).EntityID
	rich := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"cũ"}]}]}`
	seo := `"meta_title":"seo","meta_description":"mô tả","order_index":7`

	for _, c := range []struct{ entity, old, again string }{
		{"category", fmt.Sprintf(`{"name":"C","slug":"%s-c","group_id":"%s","image_url":"a.webp","content":%s,"is_featured":true,%s}`, p.slug, group, rich, seo),
			fmt.Sprintf(`{"name":"C mới","slug":"%s-c"}`, p.slug)},
		{"category_group", fmt.Sprintf(`{"name":"G2","slug":"%s-g2","image_url":"a.webp","content":%s,%s}`, p.slug, rich, seo),
			fmt.Sprintf(`{"name":"G2 mới","slug":"%s-g2"}`, p.slug)},
		{"news", fmt.Sprintf(`{"title":"Tin","slug":"%s-t","category_id":"%s","content":%s,"excerpt":"tóm","images":[{"url":"a.webp"}],"is_published":true,%s}`, p.slug, category, rich, seo),
			fmt.Sprintf(`{"title":"Tin mới","slug":"%s-t"}`, p.slug)},
		{"project_type", fmt.Sprintf(`{"name":"L2","slug":"%s-l","image":"a.webp","content":%s,"category_ids":["%s"],"is_featured":true,%s}`, p.slug, rich, category, seo),
			fmt.Sprintf(`{"name":"L2 mới","slug":"%s-l"}`, p.slug)},
		{"project", fmt.Sprintf(`{"title":"D","slug":"%s-d","project_type_id":"%s","completed_at":"2026-01-02T00:00:00Z","description":%s,"images":[{"url":"a.webp","alt":"a","caption":"a","role":"after"}],
			"client_name":"K","location":"HCM","categories":[{"category_id":"%s","condition":"new"}],"facts":{"province":"HCM","completed_precision":"day"},%s}`, p.slug, projectType, rich, category, seo),
			fmt.Sprintf(`{"title":"D mới","slug":"%s-d"}`, p.slug)},
	} {
		t.Run(c.entity, func(t *testing.T) {
			p := p
			p.t = t
			id := p.apply(c.entity, changes.ActionCreate, "", c.old).EntityID
			p.apply(c.entity, changes.ActionDelete, id, "")
			revive := p.send(c.entity, changes.ActionCreate, "", c.again)
			if revive.EntityID != id {
				t.Fatalf("not revived: %s", revive.EntityID)
			}
			if err := p.approve(revive); err != nil {
				t.Fatalf("approve: %v", err)
			}
			after := p.send(c.entity, changes.ActionUpdate, id, `{}`)
			old, now, shown := fields(t, revive.Before), fields(t, after.Before), fields(t, revive.Payload)
			for name, value := range old {
				if name == "updated_at" || name == "deleted_at" || reflect.DeepEqual(value, now[name]) {
					continue
				}
				if _, ok := shown[name]; !ok {
					t.Errorf("%s overwritten but not shown: %v -> %v", name, value, now[name])
				}
			}
		})
	}
}
