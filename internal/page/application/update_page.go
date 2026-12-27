package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func UpdatePage(ctx context.Context, repo domain.PageRepository, input domain.UpdatePageInput) (*domain.Page, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	p, err := repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperr.NewNotFoundError("page")
	}

	if err := p.Update(
		input.Title,
		input.Slug,
		input.TitleAlign,
		input.Content,
		input.IsPublished,
		input.MetaTitle,
		input.MetaDescription,
		input.OrderIndex,
	); err != nil {
		return nil, err
	}

	if err := p.SetShortTitle(input.ShortTitle); err != nil {
		return nil, err
	}

	return repo.Update(ctx, p)
}
