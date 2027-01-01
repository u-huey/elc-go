package presentation

import (
	"github.com/u-huey/elc-go/internal/news/application"
	"github.com/u-huey/elc-go/internal/news/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const NewsEntity = application.NewsEntity

type NewsChanges = application.NewsChanges

func NewNewsStore(q db.Querier) application.NewsStore {
	return infrastructure.NewPostgresNewsRepository(q)
}
