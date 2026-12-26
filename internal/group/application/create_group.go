package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/group/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateGroup(ctx context.Context, repo domain.GroupRepository, input domain.CreateGroupInput) (*domain.Group, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	g, err := domain.NewGroup(
		input.Name,
		input.Slug,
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

	g.AssignID(input.ID)
	return repo.Create(ctx, g)
}
