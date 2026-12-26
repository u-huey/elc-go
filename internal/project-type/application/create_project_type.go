package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/platform/richtext"
	"github.com/u-huey/elc-go/internal/project-type/domain"
)

func CreateProjectType(ctx context.Context, repo domain.ProjectTypeRepository, input domain.CreateProjectTypeInput) (*domain.ProjectType, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	pt, err := domain.NewProjectType(
		input.Name,
		input.Slug,
		input.Image,
		input.MetaTitle,
		input.MetaDescription,
		input.IsFeatured,
		input.OrderIndex,
		input.Content,
	)
	if err != nil {
		return nil, err
	}

	pt.AssignID(input.ID)
	return repo.Create(ctx, pt, input.CategoryIDs)
}
