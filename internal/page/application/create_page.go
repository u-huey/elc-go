package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreatePage(ctx context.Context, repo domain.PageRepository, input domain.CreatePageInput) (*domain.Page, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	p, err := domain.NewPage(
		input.Title,
		input.Slug,
		input.TitleAlign,
		input.Content,
		input.IsPublished,
		input.MetaTitle,
		input.MetaDescription,
		input.OrderIndex,
	)
	if err != nil {
		return nil, err
	}

	if err := p.SetShortTitle(input.ShortTitle); err != nil {
		return nil, err
	}

	p.AssignID(input.ID)
	return repo.Create(ctx, p)
}
