package presentation

import (
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/news/application"
	"github.com/u-huey/elc-go/internal/news/domain"
	"github.com/u-huey/elc-go/internal/news/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
)

const NewsEntity = "news"

type NewsStore interface {
	domain.NewsRepository
	Lock(ctx context.Context, id string) (*domain.News, error)
	DeletedIDBySlug(ctx context.Context, slug string) (string, error)
}

func NewNewsStore(q db.Querier) NewsStore { return infrastructure.NewPostgresNewsRepository(q) }

type NewsChanges struct {
	Repo func(db.Querier) NewsStore
}

var (
	newsCreateFields = changes.JSONFields(reflect.TypeOf(createNewsRequest{}))
	newsUpdateFields = changes.JSONFields(reflect.TypeOf(updateNewsRequest{}))
)

var newsClearable = []string{"category_id"}

func (c NewsChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	news, err := c.Repo(q).Lock(ctx, id)
	if err != nil || news == nil {
		return nil, err
	}
	return changes.Encode(news.Title(), toNewsResponse(news))
}

func (c NewsChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	out, err := changes.CanonicalRequest(action, payload, newsCreateFields, newsUpdateFields, newsClearable...)
	if err != nil {
		return nil, err
	}
	out, err = changes.DropNulls(out, "content", "images", "topic_labels")
	if err != nil || action != changes.ActionCreate {
		return out, err
	}
	return changes.Complete(out, newsCreateFields)
}

func (c NewsChanges) Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (string, error) {
	var req createNewsRequest
	if err := changes.Decode(payload, &req); err != nil {
		return "", err
	}
	return c.Repo(q).DeletedIDBySlug(ctx, req.Slug)
}

func (c NewsChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createNewsRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if string(req.Content) == "null" {
			req.Content = nil
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		input := toCreateNewsInput(req)
		input.ID = id
		_, err := application.CreateNews(ctx, repo, input)
		return err
	}

	news, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if news == nil || news.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("news")
	}
	switch action {
	case changes.ActionUpdate:
		payload, err := changes.BlankNulls(payload, newsClearable...)
		if err != nil {
			return err
		}
		var req updateNewsRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		if err := topiclabel.Check(ctx, q, req.TopicLabels); err != nil {
			return err
		}
		_, err = application.UpdateNews(ctx, repo, toUpdateNewsInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteNews(ctx, repo, id)
	case changes.ActionRestore:
		return application.RestoreNews(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
