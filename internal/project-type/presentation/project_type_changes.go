package presentation

import (
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/project-type/application"
	"github.com/u-huey/elc-go/internal/project-type/infrastructure"
)

const ProjectTypeEntity = application.ProjectTypeEntity

type ProjectTypeChanges = application.ProjectTypeChanges

func NewProjectTypeStore(q db.Querier) application.ProjectTypeStore {
	return infrastructure.NewPostgresProjectTypeRepository(q)
}
