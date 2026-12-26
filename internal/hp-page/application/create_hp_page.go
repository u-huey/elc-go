package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/hp-page/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateHpPage(ctx context.Context, repo domain.HpPageRepository, input domain.CreateHpPageInput) (*domain.HpPage, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	page, err := domain.NewHpPage(
		input.Name,
		input.Slug,
		input.ImageURL,
		input.MetaTitle,
		input.MetaDescription,
		input.OrderIndex,
		input.Content,
		input.AttributeCode,
		input.AttributeValues,
		input.CategoryIDs,
		input.BrandIDs,
	)
	if err != nil {
		return nil, err
	}

	page.AssignID(input.ID)
	return repo.Create(ctx, page)
}
