package presentation

import (
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/project/application"
	"github.com/u-huey/elc-go/internal/project/infrastructure"
)

const ProjectEntity = application.ProjectEntity

type ProjectChanges = application.ProjectChanges

func NewProjectStore(q db.Querier) application.ProjectStore {
	return infrastructure.NewPostgresProjectRepository(q)
}
