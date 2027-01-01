package presentation

import (
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/infrastructure"
)

const (
	CatalogPageEntity = application.CatalogPageEntity
	CatalogPageID     = application.CatalogPageID
)

type CatalogPageChanges = application.CatalogPageChanges

func NewCatalogPageStore(q db.Querier) application.CatalogPageStore {
	return infrastructure.NewPostgresCatalogPageRepository(q)
}
