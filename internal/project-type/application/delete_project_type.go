package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/project-type/domain"
)

func DeleteProjectType(ctx context.Context, repo domain.ProjectTypeRepository, id string) error {
	return repo.SoftDelete(ctx, id)
}
