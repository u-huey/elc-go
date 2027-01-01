package application

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/domain"
)

const (
	CatalogPageEntity = "catalog_page"
	CatalogPageID     = "00000000-0000-4000-8000-000000000001"
)

type CatalogPageStore interface {
	domain.CatalogPageRepository
	Lock(ctx context.Context) (*domain.CatalogPage, error)
}

type CatalogPageChanges struct {
	Repo func(db.Querier) CatalogPageStore
}

var catalogPageFields = changes.JSONFields(reflect.TypeOf(UpdateCatalogPageRequest{}))

func (c CatalogPageChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	if id != CatalogPageID {
		return nil, nil
	}
	page, err := c.Repo(q).Lock(ctx)
	if err != nil {
		return nil, err
	}
	return changes.Encode("Trang Tất cả sản phẩm", NewCatalogPageView(page))
}

func (c CatalogPageChanges) Normalize(_ changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.Canonical(payload, catalogPageFields)
	if err != nil {
		return nil, err
	}
	return changes.DropNulls(out, "content")
}

func (c CatalogPageChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c CatalogPageChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	if action != changes.ActionUpdate || id != CatalogPageID {
		return apperr.NewValidationError("trang Tất cả sản phẩm chỉ sửa được", nil)
	}
	repo := c.Repo(q)
	page, err := repo.Lock(ctx)
	if err != nil {
		return err
	}
	var req UpdateCatalogPageRequest
	if err := changes.Overlay(NewCatalogPageView(page), payload, &req); err != nil {
		return err
	}
	_, err = UpdateCatalogPage(ctx, repo, domain.UpdateCatalogPageInput{
		Content: req.Content, MetaTitle: req.MetaTitle, MetaDescription: req.MetaDescription,
	})
	return err
}
