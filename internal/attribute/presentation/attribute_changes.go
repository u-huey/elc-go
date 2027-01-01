package presentation

import (
	"github.com/u-huey/elc-go/internal/attribute/application"
	"github.com/u-huey/elc-go/internal/attribute/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const AttributeEntity = application.AttributeEntity

type AttributeChanges = application.AttributeChanges

func NewAttributeStore(q db.Querier) application.AttributeStore {
	return infrastructure.NewPostgresAttributeDefinitionRepository(q)
}
