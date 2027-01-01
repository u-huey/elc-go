package presentation

import (
	"github.com/u-huey/elc-go/internal/contact/application"
	"github.com/u-huey/elc-go/internal/contact/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const ContactEntity = application.ContactEntity

type ContactChanges = application.ContactChanges

func NewContactStore(q db.Querier) application.ContactStore {
	return infrastructure.NewPostgresContactRepository(q)
}
