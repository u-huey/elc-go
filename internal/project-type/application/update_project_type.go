package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/richtext"
	"github.com/u-huey/elc-go/internal/project-type/domain"
)

func UpdateProjectType(ctx context.Context, repo domain.ProjectTypeRepository, input domain.UpdateProjectTypeInput) (*domain.ProjectType, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	withCategories, err := repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if withCategories == nil {
		return nil, apperr.NewNotFoundError("project type")
	}
	pt := withCategories.ProjectType

	if err := pt.Update(input); err != nil {
		return nil, err
	}
	if input.IsFeatured != nil {
		pt.SetFeatured(*input.IsFeatured)
	}
	if input.OrderIndex != nil {
		pt.Reorder(*input.OrderIndex)
	}

	return repo.Update(ctx, pt, input.CategoryIDs)
}
