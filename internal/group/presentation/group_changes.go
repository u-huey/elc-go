package presentation

import (
	"github.com/u-huey/elc-go/internal/group/application"
	"github.com/u-huey/elc-go/internal/group/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const GroupEntity = application.GroupEntity

type GroupChanges = application.GroupChanges

func NewGroupStore(q db.Querier) application.GroupStore {
	return infrastructure.NewPostgresGroupRepository(q)
}
