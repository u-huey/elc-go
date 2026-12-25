//go:build integration

package infrastructure

import (
	"context"
	"os"
	"testing"

	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/domain"
)

func TestUpdateDoesNotRevertStatus(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer pool.Close()

	var id, status string
	if err := pool.QueryRow(ctx, "SELECT id, status FROM products WHERE deleted_at IS NULL LIMIT 1").Scan(&id, &status); err != nil {
		t.Skipf("no product row to test against: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "UPDATE products SET status = $1 WHERE id = $2", status, id)
	}()
	if _, err := pool.Exec(ctx, "UPDATE products SET status = 'proposed' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresProductRepository(pool)
	stale, err := repo.GetByID(ctx, id)
	if err != nil || stale == nil {
		t.Fatalf("GetByID: %v", err)
	}
	fresh, err := repo.GetByID(ctx, id)
	if err != nil || fresh == nil {
		t.Fatalf("GetByID: %v", err)
	}
	if err := fresh.Product.Approve(); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveStatus(ctx, fresh.Product); err != nil {
		t.Fatalf("SaveStatus: %v", err)
	}

	if _, err := repo.Update(ctx, stale.Product, nil, nil, nil); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := repo.GetByID(ctx, id)
	if err != nil || got == nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Product.Status() != domain.ProductStatusPublished {
		t.Errorf("status = %s after the stale PUT, want published", got.Product.Status())
	}
}
