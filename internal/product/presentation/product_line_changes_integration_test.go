//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
	"github.com/u-huey/elc-go/internal/product/infrastructure"
)

type tokenIsUser struct{}

func (tokenIsUser) Verify(token string) (httpserver.Claims, error) {
	return httpserver.Claims{UserID: token, Role: "user"}, nil
}

type anyApprover struct{}

func (anyApprover) CanApprove(context.Context, string) (bool, error) { return true, nil }

func TestProductLineWritesWaitForApproval(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	var brandID string
	if err := pool.QueryRow(ctx, "SELECT id FROM brands LIMIT 1").Scan(&brandID); err != nil {
		t.Fatalf("brand: %v", err)
	}
	user := func(name string) (id string) {
		email := fmt.Sprintf("%s-%d@example.com", name, time.Now().UnixNano())
		if err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'user', 'active') RETURNING id", email).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		return id
	}
	writer, approver := user("writer"), user("approver")
	code := fmt.Sprintf("IT-POOL-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM content_changes WHERE requested_by = $1", writer)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id IN ($1, $2)", writer, approver)
		_, _ = pool.Exec(ctx, "DELETE FROM product_lines WHERE code = $1", code)
	})

	svc := changesapplication.NewService(changesinfra.NewStore(pool), anyApprover{})
	svc.Register(application.ProductLineEntity, application.ProductLineChanges{Repo: func(q db.Querier) domain.ProductLineRepository {
		return infrastructure.NewPostgresProductLineRepository(q)
	}})
	router := chi.NewRouter()
	RegisterProductLineRoutes(router, NewProductLineHandler(infrastructure.NewPostgresProductLineRepository(pool), svc), tokenIsUser{})
	changespresentation.RegisterRoutes(router, changespresentation.NewHandler(svc), tokenIsUser{})

	call := func(actor, method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+actor)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, rec.Code, rec.Body)
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out
	}
	row := func() (name string, deleted bool) {
		err := pool.QueryRow(ctx, "SELECT name, deleted_at IS NOT NULL FROM product_lines WHERE code = $1", code).Scan(&name, &deleted)
		if err != nil {
			return "", false
		}
		return name, deleted
	}
	approve := func(change map[string]any) {
		t.Helper()
		call(approver, http.MethodPost, fmt.Sprintf("/changes/%s/approve", change["change_id"]), `{"version":1}`, http.StatusOK)
	}

	create := fmt.Sprintf(`{"brand_id":%q,"code":%q,"name":"Dòng A","tier_rank":1}`, brandID, code)
	change := call(writer, http.MethodPost, "/product-lines", create, http.StatusAccepted)
	twin := call(writer, http.MethodPost, "/product-lines", create, http.StatusAccepted)
	if name, _ := row(); name != "" {
		t.Fatal("create must not write before approval")
	}
	call(writer, http.MethodPost, fmt.Sprintf("/changes/%s/approve", change["change_id"]), `{"version":1}`, http.StatusForbidden)
	approve(change)
	if name, _ := row(); name != "Dòng A" {
		t.Fatalf("after approve: %q", name)
	}
	if got := call(approver, http.MethodPost, fmt.Sprintf("/changes/%s/approve", twin["change_id"]), `{"version":1}`, http.StatusConflict); got["code"] != "APPLY_FAILED" {
		t.Errorf("duplicate code: %v", got)
	}
	call(writer, http.MethodPost, "/product-lines", create, http.StatusConflict)

	path := fmt.Sprintf("/product-lines/%s", change["entity_id"])
	update := call(writer, http.MethodPut, path, `{"name":"Dòng B","tier_rank":2}`, http.StatusAccepted)
	if name, _ := row(); name != "Dòng A" {
		t.Fatalf("update wrote early: %q", name)
	}
	approve(update)

	remove := call(writer, http.MethodDelete, path, "", http.StatusAccepted)
	if _, deleted := row(); deleted {
		t.Fatal("delete wrote early")
	}
	approve(remove)
	if name, deleted := row(); name != "Dòng B" || !deleted {
		t.Fatalf("after delete: %q %v", name, deleted)
	}

	restore := call(writer, http.MethodPost, path+"/restore", "", http.StatusAccepted)
	approve(restore)
	if _, deleted := row(); deleted {
		t.Fatal("restore not applied")
	}
	call(writer, http.MethodPost, path+"/restore", "", http.StatusNotFound)
	call(writer, http.MethodPut, path, `{"name":"","tier_rank":2}`, http.StatusBadRequest)
}
