package presentation

import (
	"github.com/u-huey/elc-go/internal/category/application"
	"github.com/u-huey/elc-go/internal/category/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const CategoryEntity = application.CategoryEntity

type CategoryChanges = application.CategoryChanges

func NewCategoryStore(q db.Querier) application.CategoryStore {
	return infrastructure.NewPostgresCategoryRepository(q)
}
