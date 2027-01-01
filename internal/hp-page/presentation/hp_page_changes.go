package presentation

import (
	"github.com/u-huey/elc-go/internal/hp-page/application"
	"github.com/u-huey/elc-go/internal/hp-page/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const HpPageEntity = application.HpPageEntity

type HpPageChanges = application.HpPageChanges

func NewHpPageStore(q db.Querier) application.HpPageStore {
	return infrastructure.NewPostgresHpPageRepository(q)
}
