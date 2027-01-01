package presentation

import (
	"github.com/u-huey/elc-go/internal/faq/application"
	"github.com/u-huey/elc-go/internal/faq/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const (
	FAQEntity      = application.FAQEntity
	FAQOrderEntity = application.FAQOrderEntity
)

type (
	FAQChanges      = application.FAQChanges
	FAQOrderChanges = application.FAQOrderChanges
)

func NewFAQStore(q db.Querier) application.FAQStore {
	return infrastructure.NewPostgresFAQRepository(q)
}
