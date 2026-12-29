package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/richtext"
	"github.com/u-huey/elc-go/internal/service/domain"
)

func UpdateService(ctx context.Context, repo domain.ServiceRepository, input domain.UpdateServiceInput) (*domain.Service, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	existing, err := repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, apperr.NewNotFoundError("service")
	}
	service := existing.Service

	if err := service.Update(input); err != nil {
		return nil, err
	}
	if input.ShortTitle != nil {
		if err := service.SetShortTitle(input.ShortTitle); err != nil {
			return nil, err
		}
	}

	service.SetTopicLabels(input.TopicLabels)

	updated, err := repo.Update(ctx, service)
	if err != nil {
		return nil, err
	}
	if input.CategoryIDs != nil {
		if err := repo.SetCategories(ctx, updated.ID(), input.CategoryIDs); err != nil {
			return nil, err
		}
	}
	return updated, nil
}
