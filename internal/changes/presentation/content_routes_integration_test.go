//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
	hppagepresentation "github.com/u-huey/elc-go/internal/hp-page/presentation"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
	pagepresentation "github.com/u-huey/elc-go/internal/page/presentation"
	productpresentation "github.com/u-huey/elc-go/internal/product/presentation"
	projecttypepresentation "github.com/u-huey/elc-go/internal/project-type/presentation"
	projectpresentation "github.com/u-huey/elc-go/internal/project/presentation"
	servicepresentation "github.com/u-huey/elc-go/internal/service/presentation"
)

func TestContentWriteRoutesWaitForApproval(t *testing.T) {
	p := newContentPool(t)
	q := p.conn
	p.svc.Register(faqpresentation.FAQEntity, faqpresentation.FAQChanges{Repo: faqpresentation.NewFAQStore})
	p.svc.Register(hppagepresentation.HpPageEntity, hppagepresentation.HpPageChanges{Repo: hppagepresentation.NewHpPageStore})
	p.svc.Register(servicepresentation.ServiceEntity, servicepresentation.ServiceChanges{Repo: servicepresentation.NewServiceStore})
	p.svc.Register(projectpresentation.ProjectEntity, projectpresentation.ProjectChanges{Repo: projectpresentation.NewProjectStore})
	p.svc.Register(projecttypepresentation.ProjectTypeEntity, projecttypepresentation.ProjectTypeChanges{Repo: projecttypepresentation.NewProjectTypeStore})
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM faqs WHERE question LIKE $1",
			"DELETE FROM hp_pages WHERE slug LIKE $1",
			"DELETE FROM services WHERE slug LIKE $1",
			"DELETE FROM projects WHERE slug LIKE $1",
			"DELETE FROM project_type WHERE slug LIKE $1",
			"DELETE FROM urls WHERE path LIKE '/%/' || $1",
		} {
			_, _ = q.Exec(context.Background(), query, p.slug+"%")
		}
	})

	router := chi.NewRouter()
	auth := tokenIsUser{}
	newspresentation.RegisterRoutes(router, newspresentation.NewNewsHandler(newspresentation.NewNewsStore(q), p.svc), auth)
	pagepresentation.RegisterRoutes(router, pagepresentation.NewPageHandler(pagepresentation.NewPageStore(q), p.svc), auth)
	servicepresentation.RegisterRoutes(router, servicepresentation.NewServiceHandler(servicepresentation.NewServiceStore(q), p.svc), auth)
	projectpresentation.RegisterRoutes(router, projectpresentation.NewProjectHandler(projectpresentation.NewProjectStore(q), p.svc), auth)
	projecttypepresentation.RegisterRoutes(router, projecttypepresentation.NewProjectTypeHandler(projecttypepresentation.NewProjectTypeStore(q), p.svc), auth)
	hppagepresentation.RegisterRoutes(router, hppagepresentation.NewHpPageHandler(hppagepresentation.NewHpPageStore(q), p.svc), auth)
	faqpresentation.RegisterRoutes(router, faqpresentation.NewFAQHandler(faqpresentation.NewFAQStore(q), p.svc), auth)
	productpresentation.RegisterCatalogPageRoutes(router, productpresentation.NewCatalogPageHandler(productpresentation.NewCatalogPageStore(q), p.svc), auth)

	call := func(method, path, body string, want int) map[string]string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.writer)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, rec.Code, rec.Body)
		}
		out := map[string]string{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}
	approve := func(changeID string) {
		t.Helper()
		d, err := p.svc.Get(context.Background(), changeID, p.writer)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.approve(d.Change); err != nil {
			t.Fatalf("approve %s %s: %v", d.Change.Action, d.Change.EntityType, err)
		}
	}
	owner := p.scalar("SELECT id FROM products WHERE slug = 'seed-san-pham'")
	brand := p.scalar("SELECT id FROM brands WHERE slug = 'seed-hang'")

	for _, kind := range []struct {
		path, admin, table, create, update string
		restore                            bool
	}{
		{"/news", "/news", "news", `{"title":"T","slug":"%[1]s"}`, `{"title":"mới"}`, true},
		{"/pages", "/pages", "pages", `{"title":"T","slug":"%[1]s-p"}`, `{"title":"mới"}`, true},
		{"/services", "/services", "services", `{"title":"T","slug":"%[1]s-s"}`, `{"title":"mới"}`, true},
		{"/projects", "/projects", "projects", `{"title":"T","slug":"%[1]s-d"}`, `{"title":"mới"}`, true},
		{"/project-types", "/project-types", "project_type", `{"name":"T","slug":"%[1]s-l"}`, `{"name":"mới"}`, false},
		{"/hp-pages", "/hp-pages", "hp_pages", `{"name":"T","slug":"%[1]s-h","category_ids":[],"attribute_values":[],"brand_ids":["` + brand + `"]}`, `{"name":"mới"}`, true},
		{"/admin/faqs", "/admin/faqs", "faqs", `{"owner_type":"product","owner_id":"` + owner + `","question":"%[1]s","answer":"a"}`, `{"answer":"mới"}`, false},
	} {
		create := call(http.MethodPost, kind.path, fmt.Sprintf(kind.create, p.slug), http.StatusAccepted)
		count := "SELECT count(*) FROM " + kind.table + " WHERE id = $1"
		if n := p.scalar(count, create["entity_id"]); n != "0" {
			t.Fatalf("%s: pending create wrote %s", kind.path, n)
		}
		approve(create["change_id"])
		item := kind.admin + "/" + create["entity_id"]
		live := "SELECT to_jsonb(t)::text FROM " + kind.table + " t WHERE id = $1"
		unchanged := func(method, path, body string) string {
			t.Helper()
			before := p.scalar(live, create["entity_id"])
			out := call(method, path, body, http.StatusAccepted)
			if got := p.scalar(live, create["entity_id"]); got != before {
				t.Fatalf("%s %s changed content before approval: %s", method, path, got)
			}
			return out["change_id"]
		}
		approve(unchanged(http.MethodPut, item, kind.update))
		approve(unchanged(http.MethodDelete, item, ""))
		if kind.restore {
			approve(unchanged(http.MethodPost, item+"/restore", ""))
		}
		call(http.MethodPut, kind.admin+"/khong-phai-uuid", `{}`, http.StatusBadRequest)
		call(http.MethodPost, kind.path, `[]`, http.StatusBadRequest)
	}

	t.Cleanup(func() {
		_, _ = q.Exec(context.Background(), "UPDATE product_catalog_page SET content = NULL, meta_title = NULL, meta_description = NULL")
	})
	catalog := call(http.MethodPut, "/catalog-page", `{"meta_title":"mới"}`, http.StatusAccepted)
	if got := p.scalar("SELECT COALESCE(meta_title, '-') FROM product_catalog_page"); got != "-" || catalog["entity_id"] != productpresentation.CatalogPageID {
		t.Fatalf("catalog page: %q %v", got, catalog)
	}
	approve(catalog["change_id"])

	project := call(http.MethodPost, "/projects", fmt.Sprintf(`{"title":"P","slug":"%s-patch"}`, p.slug), http.StatusAccepted)
	item := "/projects/" + project["entity_id"]
	call(http.MethodPatch, item+"/order", `{"order_index":1}`, http.StatusConflict)
	approve(project["change_id"])
	call(http.MethodPut, item, `{"title":"đang chờ"}`, http.StatusAccepted)
	call(http.MethodPatch, item+"/featured", `{"value":true}`, http.StatusAccepted)
	call(http.MethodPatch, item+"/publish", `{"value":true}`, http.StatusBadRequest)
	last := call(http.MethodPatch, item+"/order", `{"order_index":5}`, http.StatusAccepted)
	approve(last["change_id"])
	got := p.scalar("SELECT concat_ws('|', title, is_featured, order_index, is_published) FROM projects WHERE id = $1", project["entity_id"])
	if got != "đang chờ|t|5|f" {
		t.Errorf("patches must keep the pending edit: %s", got)
	}
	call(http.MethodDelete, item, "", http.StatusAccepted)
	call(http.MethodPatch, item+"/order", `{"order_index":1}`, http.StatusConflict)
}
