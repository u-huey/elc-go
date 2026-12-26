//go:build integration

package presentation

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/platform/db"
)

func TestFailedCategoryWriteLeavesDefinitionAsItWas(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	code := fmt.Sprintf("it_tx_%d", time.Now().UnixNano())
	t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM attribute_definitions WHERE code LIKE $1", code+"%") })

	h := NewAttributeDefinitionHandler(NewAttributeStore(pool))
	router := chi.NewRouter()
	router.Post("/", h.Create)
	router.Put("/{id}", h.Update)
	call := func(method, path, body string) int {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code
	}
	scalar := func(query string, args ...any) (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, query, args...).Scan(&out); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}
	category := scalar("SELECT id FROM categories WHERE slug = 'seed-danh-muc'")
	missing := "00000000-0000-0000-0000-000000000000"

	if status := call(http.MethodPost, "/", fmt.Sprintf(`{"code":"%s","name":"A","data_type":"text","category_ids":["%s"]}`, code, category)); status != http.StatusCreated {
		t.Fatalf("create: %d", status)
	}
	id := scalar("SELECT id FROM attribute_definitions WHERE code = $1", code)
	state := func() string {
		return scalar(`SELECT concat_ws('|', name, (SELECT count(*) FROM category_attribute_definitions WHERE attribute_definition_id = d.id))
			FROM attribute_definitions d WHERE id = $1`, id)
	}

	if status := call(http.MethodPut, "/"+id, fmt.Sprintf(`{"name":"B","category_ids":["%s"]}`, missing)); status < http.StatusBadRequest {
		t.Fatalf("update with a missing category: %d", status)
	}
	if got := state(); got != "A|1" {
		t.Errorf("failed update must change nothing: %q", got)
	}

	if status := call(http.MethodPost, "/", fmt.Sprintf(`{"code":"%s_2","name":"A","data_type":"text","category_ids":["%s"]}`, code, missing)); status < http.StatusBadRequest {
		t.Fatalf("create with a missing category: %d", status)
	}
	if n := scalar("SELECT count(*) FROM attribute_definitions WHERE code = $1", code+"_2"); n != "0" {
		t.Errorf("failed create must leave no definition: %s", n)
	}
}
