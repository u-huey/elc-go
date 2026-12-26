package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/branch/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateBranch(ctx context.Context, repo domain.BranchRepository, input domain.CreateBranchInput) (*domain.Branch, error) {
	if err := richtext.Validate("description", input.Description); err != nil {
		return nil, err
	}
	b, err := domain.NewBranch(
		input.Name,
		input.Slug,
		input.Address,
		input.Phone,
		input.Email,
		input.MapsURL,
		input.MapsEmbed,
		input.NameAlign,
		input.ProvinceName,
		input.WardName,
		input.PostalCode,
		input.Description,
		input.Images,
		input.IsPublished,
		input.OrderIndex,
		input.MetaTitle,
		input.MetaDescription,
	)
	if err != nil {
		return nil, err
	}

	b.AssignID(input.ID)
	return repo.Create(ctx, b)
}
