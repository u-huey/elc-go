//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	pagepresentation "github.com/u-huey/elc-go/internal/page/presentation"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
)

func TestShortTitleThroughPool(t *testing.T) {
	p := newPool(t)
	p.svc.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	p.svc.Register(pagepresentation.PageEntity, pagepresentation.PageChanges{Repo: pagepresentation.NewPageStore})
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	p.svc.Register(servicepresentation.ServiceEntity, servicepresentation.ServiceChanges{Repo: servicepresentation.NewServiceStore})
	like := p.slug + "%"
	t.Cleanup(func() {
		for _, q := range []string{
			"DELETE FROM news WHERE slug LIKE $1",
			"DELETE FROM pages WHERE slug LIKE $1",
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/tin-tuc/' || $1 OR path LIKE '/du-an/' || $1 OR path LIKE '/dich-vu/' || $1 OR path LIKE '/' || $1",
		} {
			_, _ = p.conn.Exec(context.Background(), q, like)
		}
	})

	for _, c := range []struct{ entity, table string }{
		{"news", "news"}, {"page", "pages"}, {"project", "projects"}, {"service", "services"},
	} {
		t.Run(c.entity, func(t *testing.T) {
			p := p
			p.t = t
			slug := p.slug + "-" + c.entity
			create := func(short string) string {
				return fmt.Sprintf(`{"title":"Tiêu đề dài","slug":"%s"%s}`, slug, short)
			}
			made := p.apply(c.entity, changes.ActionCreate, "", create(`,"short_title":"  Ngắn  "`))
			id := made.EntityID
			row := func() string {
				return p.scalar("SELECT COALESCE(short_title, '-') FROM "+c.table+" WHERE id = $1", id)
			}
			expect := func(step, want string) {
				t.Helper()
				if got := row(); got != want {
					t.Errorf("%s: want %q got %q", step, want, got)
				}
			}
			expect("create", "Ngắn")

			kept := p.apply(c.entity, changes.ActionUpdate, id, `{}`)
			expect("missing keeps", "Ngắn")
			if got := fields(t, kept.Before)["short_title"]; got != "Ngắn" {
				t.Errorf("before: %s", kept.Before)
			}
			renamed := p.apply(c.entity, changes.ActionUpdate, id, `{"short_title":"Tên mới"}`)
			expect("update", "Tên mới")
			if got := fields(t, renamed.Payload)["short_title"]; got != "Tên mới" {
				t.Errorf("payload: %s", renamed.Payload)
			}

			long := fmt.Sprintf(`{"short_title":"%s"}`, strings.Repeat("ạ", 41))
			if _, err := p.submit(c.entity, changes.ActionUpdate, id, long); code(err) != "VALIDATION_ERROR" {
				t.Errorf("41 runes: %v", err)
			}
			p.apply(c.entity, changes.ActionUpdate, id, fmt.Sprintf(`{"short_title":"%s"}`, strings.Repeat("ạ", 40)))
			expect("40 runes", strings.Repeat("ạ", 40))

			cleared := p.apply(c.entity, changes.ActionUpdate, id, `{"short_title":""}`)
			expect("empty clears", "-")
			if got, ok := fields(t, cleared.Payload)["short_title"]; !ok || got != "" {
				t.Errorf("clear payload: %s", cleared.Payload)
			}
			empty := p.apply(c.entity, changes.ActionUpdate, id, `{}`)
			if _, ok := fields(t, empty.Before)["short_title"]; ok {
				t.Errorf("unset short_title must be omitted so pending changes made before this field stay approvable: %s", empty.Before)
			}

			p.apply(c.entity, changes.ActionUpdate, id, `{"short_title":"Giữ"}`)
			p.apply(c.entity, changes.ActionDelete, id, "")
			p.apply(c.entity, changes.ActionRestore, id, "")
			expect("restore keeps", "Giữ")
			if c.entity == "news" || c.entity == "project" {
				p.apply(c.entity, changes.ActionDelete, id, "")
				id = p.apply(c.entity, changes.ActionCreate, "", create("")).EntityID
				expect("revive resets", "-")
			}
		})
	}
}
