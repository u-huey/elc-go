package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/news/domain"
	"github.com/u-huey/elc-go/internal/platform/richtext"
)

func CreateNews(ctx context.Context, repo domain.NewsRepository, input domain.CreateNewsInput) (*domain.News, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	news, err := domain.NewNews(
		input.Title,
		input.Slug,
		input.TitleAlign,
		input.Images,
		input.Content,
		input.Excerpt,
		input.CategoryID,
		input.IsPublished,
		input.MetaTitle,
		input.MetaDescription,
		input.OrderIndex,
	)
	if err != nil {
		return nil, err
	}

	if err := news.SetShortTitle(input.ShortTitle); err != nil {
		return nil, err
	}

	news.SetTopicLabels(input.TopicLabels)
	news.AssignID(input.ID)
	return repo.Create(ctx, news)
}
