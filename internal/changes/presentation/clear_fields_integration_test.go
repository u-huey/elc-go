//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	contactpresentation "github.com/u-huey/elc-go/internal/contact/presentation"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
)

func TestNullClearsAndMissingKeeps(t *testing.T) {
	p := newPool(t)
	p.svc.Register(contactpresentation.ContactEntity, contactpresentation.ContactChanges{Repo: contactpresentation.NewContactStore})
	p.svc.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	p.svc.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	like := p.slug + "%"
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM news WHERE slug LIKE $1",
			"DELETE FROM contacts WHERE value LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/du-an/' || $1 OR path LIKE '/tin-tuc/' || $1 OR path LIKE '/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, like)
		}
	})

	group := p.apply("category_group", changes.ActionCreate, "", fmt.Sprintf(`{"name":"G","slug":"%s-g"}`, p.slug)).EntityID
	category := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	projectType := p.apply("project_type", changes.ActionCreate, "", fmt.Sprintf(`{"name":"L","slug":"%s"}`, p.slug)).EntityID
	seo := `"meta_title":"seo","meta_description":"mô tả"`
	seoNull := `"meta_title":null,"meta_description":null`

	for _, c := range []struct {
		entity, table, create, clear string
		columns                      []string
	}{
		{"category", "categories", fmt.Sprintf(`{"name":"C","slug":"%s-c","group_id":"%s","image_url":"a.webp",%s}`, p.slug, group, seo),
			`{"group_id":null,"image_url":null,` + seoNull + `}`, []string{"group_id", "image_url", "meta_title", "meta_description"}},
		{"category_group", "group_categories", fmt.Sprintf(`{"name":"G2","slug":"%s-g2","image_url":"a.webp",%s}`, p.slug, seo),
			`{"image_url":null,` + seoNull + `}`, []string{"image_url", "meta_title", "meta_description"}},
		{"contact", "contacts", fmt.Sprintf(`{"type":"phone","value":"%s","label":"nhãn"}`, p.slug),
			`{"label":null}`, []string{"label"}},
		{"project_type", "project_type", fmt.Sprintf(`{"name":"L2","slug":"%s-l2","image":"a.webp",%s}`, p.slug, seo),
			`{"image":null,` + seoNull + `}`, []string{"image", "meta_title", "meta_description"}},
		{"news", "news", fmt.Sprintf(`{"title":"Tin","slug":"%s","category_id":"%s","content":{"type":"doc"}}`, p.slug, category),
			`{"category_id":null}`, []string{"category_id"}},
		{"project", "projects", fmt.Sprintf(`{"title":"D","slug":"%s-d","project_type_id":"%s","completed_at":"2026-01-02T00:00:00Z"}`, p.slug, projectType),
			`{"project_type_id":null,"completed_at":null}`, []string{"project_type_id", "completed_at"}},
	} {
		t.Run(c.entity, func(t *testing.T) {
			p := p
			p.t = t
			id := p.apply(c.entity, changes.ActionCreate, "", c.create).EntityID
			row := func() string {
				exprs := make([]string, len(c.columns))
				for i, column := range c.columns {
					exprs[i] = "COALESCE(" + column + "::text, '-')"
				}
				return p.scalar("SELECT concat_ws('|', "+strings.Join(exprs, ",")+") FROM "+c.table+" WHERE id = $1", id)
			}
			filled := row()
			if strings.Contains(filled, "-|") || filled == "-" {
				t.Fatalf("create: %s", filled)
			}
			p.apply(c.entity, changes.ActionUpdate, id, `{}`)
			if got := row(); got != filled {
				t.Errorf("missing fields lost: want %q got %q", filled, got)
			}
			p.apply(c.entity, changes.ActionUpdate, id, c.clear)
			if got, want := row(), strings.TrimSuffix(strings.Repeat("-|", len(c.columns)), "|"); got != want {
				t.Errorf("explicit null must clear %v: got %q", c.columns, got)
			}
		})
	}
}
