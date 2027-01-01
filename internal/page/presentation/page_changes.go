package presentation

import (
	"github.com/u-huey/elc-go/internal/page/application"
	"github.com/u-huey/elc-go/internal/page/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const PageEntity = application.PageEntity

type PageChanges = application.PageChanges

func NewPageStore(q db.Querier) application.PageStore {
	return infrastructure.NewPostgresPageRepository(q)
}
