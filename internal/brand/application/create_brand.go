package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/brand/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateBrand(ctx context.Context, repo domain.BrandRepository, input domain.CreateBrandInput) (*domain.Brand, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	brand, err := domain.NewBrand(
		input.Name,
		input.Slug,
		input.LogoURL,
		input.MetaTitle,
		input.MetaDescription,
		input.IsFeatured,
		input.OrderIndex,
		input.Content,
		input.WarrantyPolicy,
	)
	if err != nil {
		return nil, err
	}

	brand.AssignID(input.ID)
	return repo.Create(ctx, brand)
}
