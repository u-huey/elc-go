package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/category/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateCategory(ctx context.Context, repo domain.CategoryRepository, input domain.CreateCategoryInput) (*domain.Category, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	c, err := domain.NewCategory(
		input.Name,
		input.Slug,
		input.GroupID,
		input.ImageURL,
		input.MetaTitle,
		input.MetaDescription,
		input.IsFeatured,
		input.IsHidden,
		input.OrderIndex,
		input.Content,
	)
	if err != nil {
		return nil, err
	}

	c.AssignID(input.ID)
	return repo.Create(ctx, c)
}
