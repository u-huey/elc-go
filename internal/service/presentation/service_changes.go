package presentation

import (
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/service/application"
	"github.com/u-huey/elc-go/internal/service/infrastructure"
)

const ServiceEntity = application.ServiceEntity

type ServiceChanges = application.ServiceChanges

func NewServiceStore(q db.Querier) application.ServiceStore {
	return infrastructure.NewPostgresServiceRepository(q)
}
