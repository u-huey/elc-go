package presentation

import (
	"github.com/u-huey/elc-go/internal/branch/application"
	"github.com/u-huey/elc-go/internal/branch/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const BranchEntity = application.BranchEntity

type BranchChanges = application.BranchChanges

func NewBranchStore(q db.Querier) application.BranchStore {
	return infrastructure.NewPostgresBranchRepository(q)
}
