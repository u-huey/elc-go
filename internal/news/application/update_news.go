package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/news/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/blank"
	"github.com/u-huey/elc-go/internal/platform/richtext"
	"github.com/u-huey/elc-go/internal/platform/seo"
)

func UpdateNews(ctx context.Context, repo domain.NewsRepository, input domain.UpdateNewsInput) (*domain.News, error) {
	if err := richtext.Validate("content", input.Content); err != nil {
		return nil, err
	}
	news, err := repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if news == nil {
		return nil, apperr.NewNotFoundError("news")
	}

	if input.Title != nil {
		if err := news.UpdateTitle(*input.Title); err != nil {
			return nil, err
		}
	}
	if input.TitleAlign != nil {
		if err := news.UpdateTitleAlign(*input.TitleAlign); err != nil {
			return nil, err
		}
	}
	if input.Slug != nil {
		if err := news.UpdateSlug(*input.Slug); err != nil {
			return nil, err
		}
	}
	if input.Images != nil {
		news.UpdateImages(input.Images)
	}
	if input.Content != nil {
		news.UpdateContent(input.Content)
	}
	if input.Excerpt != nil {
		news.UpdateExcerpt(*input.Excerpt)
	}
	if input.CategoryID != nil {
		news.UpdateCategoryID(blank.ToNil(input.CategoryID))
	}
	if input.IsPublished != nil {
		news.SetPublished(*input.IsPublished)
	}
	if input.MetaTitle != nil && !seo.Unchanged(news.MetaTitle(), input.MetaTitle) {
		if err := news.UpdateMetaTitle(input.MetaTitle); err != nil {
			return nil, err
		}
	}
	if input.MetaDescription != nil && !seo.Unchanged(news.MetaDescription(), input.MetaDescription) {
		if err := news.UpdateMetaDescription(input.MetaDescription); err != nil {
			return nil, err
		}
	}
	if input.OrderIndex != nil {
		news.Reorder(*input.OrderIndex)
	}

	if input.ShortTitle != nil {
		if err := news.SetShortTitle(input.ShortTitle); err != nil {
			return nil, err
		}
	}

	news.SetTopicLabels(input.TopicLabels)

	return repo.Update(ctx, news)
}
