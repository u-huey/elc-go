package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/platform/richtext"
	"github.com/u-huey/elc-go/internal/product/domain"
)

func GetCatalogPage(ctx context.Context, repo domain.CatalogPageRepository) (*domain.CatalogPage, error) {
	return repo.Get(ctx)
}

func UpdateCatalogPage(ctx context.Context, repo domain.CatalogPageRepository, input domain.UpdateCatalogPageInput) (*domain.CatalogPage, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	return repo.Update(ctx, input)
}
