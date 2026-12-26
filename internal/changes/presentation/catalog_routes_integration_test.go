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

	attributepresentation "github.com/u-huey/elc-go/internal/attribute/presentation"
	brandpresentation "github.com/u-huey/elc-go/internal/brand/presentation"
	categorypresentation "github.com/u-huey/elc-go/internal/category/presentation"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	grouppresentation "github.com/u-huey/elc-go/internal/group/presentation"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type tokenIsUser struct{}

func (tokenIsUser) Verify(token string) (httpserver.Claims, error) {
	return httpserver.Claims{UserID: token, Role: "super_admin"}, nil
}

func TestCatalogWriteRoutesWaitForApproval(t *testing.T) {
	p := newPool(t)
	q := p.conn
	router := chi.NewRouter()
	brandpresentation.RegisterRoutes(router, brandpresentation.NewBrandHandler(brandpresentation.NewBrandStore(q), p.svc), tokenIsUser{})
	categorypresentation.RegisterRoutes(router, categorypresentation.NewCategoryHandler(categorypresentation.NewCategoryStore(q), p.svc), tokenIsUser{})
	grouppresentation.RegisterRoutes(router, grouppresentation.NewGroupHandler(grouppresentation.NewGroupStore(q), p.svc), tokenIsUser{})
	attributepresentation.RegisterRoutes(router, attributepresentation.NewAttributeDefinitionHandler(attributepresentation.NewAttributeStore(q), p.svc), tokenIsUser{})

	call := func(method, path, body string) (int, map[string]string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.writer)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		out := map[string]string{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	waits := func(method, path, body string) *changes.Change {
		t.Helper()
		status, out := call(method, path, body)
		if status != http.StatusAccepted {
			t.Fatalf("%s %s: want 202, got %d %v", method, path, status, out)
		}
		d, err := p.svc.Get(context.Background(), out["change_id"], p.writer)
		if err != nil || d.Change.EntityID != out["entity_id"] {
			t.Fatalf("%s %s: %v %v", method, path, err, out)
		}
		return d.Change
	}
	approved := func(method, path, body string) string {
		t.Helper()
		c := waits(method, path, body)
		if err := p.approve(c); err != nil {
			t.Fatalf("approve %s %s: %v", method, path, err)
		}
		return c.EntityID
	}

	for _, kind := range []struct{ path, table, create string }{
		{"/brands", "brands", `{"name":"%[1]s","slug":"%[1]s"}`},
		{"/categories", "categories", `{"name":"C","slug":"%[1]s-c"}`},
		{"/groups", "group_categories", `{"name":"G","slug":"%[1]s-g"}`},
		{"/attribute-definitions", "attribute_definitions", `{"code":"%[1]s","name":"A","data_type":"text"}`},
	} {
		pending := waits(http.MethodPost, kind.path, fmt.Sprintf(kind.create, p.slug))
		count := "SELECT count(*) FROM " + kind.table + " WHERE id = $1"
		if n := p.scalar(count, pending.EntityID); n != "0" {
			t.Fatalf("%s: pending create wrote %s", kind.path, n)
		}
		if err := p.approve(pending); err != nil {
			t.Fatalf("%s: %v", kind.path, err)
		}
		item := kind.path + "/" + pending.EntityID
		live := "SELECT concat_ws('|', name, deleted_at IS NULL) FROM " + kind.table + " WHERE id = $1"
		before := p.scalar(live, pending.EntityID)

		for _, write := range [][3]string{{http.MethodPut, item, `{"name":"mới"}`}, {http.MethodDelete, item, ""}} {
			waits(write[0], write[1], write[2])
			if got := p.scalar(live, pending.EntityID); got != before {
				t.Fatalf("%s %s changed content before approval: %q", write[0], write[1], got)
			}
		}
		approved(http.MethodDelete, item, "")
		approved(http.MethodPost, item+"/restore", "")
		if status, _ := call(http.MethodPut, kind.path+"/khong-phai-uuid", `{}`); status != http.StatusBadRequest {
			t.Errorf("%s bad id: %d", kind.path, status)
		}
		if status, _ := call(http.MethodPost, kind.path, `[]`); status != http.StatusBadRequest {
			t.Errorf("%s bad body: %d", kind.path, status)
		}
	}
}

func TestAttachAndDetachKeepThePendingEdit(t *testing.T) {
	p := newPool(t)
	router := chi.NewRouter()
	attributepresentation.RegisterRoutes(router, attributepresentation.NewAttributeDefinitionHandler(attributepresentation.NewAttributeStore(p.conn), p.svc), tokenIsUser{})
	first := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	second := p.scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc-2'")
	create := p.send("attribute_definition", changes.ActionCreate, "",
		fmt.Sprintf(`{"code":"%s","name":"A","data_type":"text","category_ids":["%s"]}`, p.slug, first))

	call := func(method, path, body string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, "/attribute-definitions/"+create.EntityID+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.writer)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, rec.Code, rec.Body)
		}
	}
	attach := fmt.Sprintf(`{"category_ids":["%s"]}`, second)
	call(http.MethodPost, "/categories", attach, http.StatusConflict)
	if err := p.approve(create); err != nil {
		t.Fatal(err)
	}

	call(http.MethodPut, "", `{"name":"B"}`, http.StatusAccepted)
	call(http.MethodPost, "/categories", attach, http.StatusAccepted)
	call(http.MethodDelete, "/categories/"+first, "", http.StatusAccepted)
	id := p.scalar("SELECT id FROM content_changes WHERE entity_id = $1 AND status = 'pending'", create.EntityID)
	d, err := p.svc.Get(context.Background(), id, p.writer)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.approve(d.Change); err != nil {
		t.Fatal(err)
	}
	got := p.scalar(`SELECT concat_ws('|', name, (SELECT string_agg(category_id::text, ',') FROM category_attribute_definitions WHERE attribute_definition_id = d.id))
		FROM attribute_definitions d WHERE id = $1`, create.EntityID)
	if got != "B|"+second {
		t.Errorf("want B|%s, got %s", second, got)
	}
}
