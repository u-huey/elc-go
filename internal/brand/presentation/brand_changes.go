package presentation

import (
	"github.com/u-huey/elc-go/internal/brand/application"
	"github.com/u-huey/elc-go/internal/brand/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const BrandEntity = application.BrandEntity

type BrandChanges = application.BrandChanges

func NewBrandStore(q db.Querier) application.BrandStore {
	return infrastructure.NewPostgresBrandRepository(q)
}
