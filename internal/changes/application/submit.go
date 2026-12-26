package application

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type SubmitInput struct {
	EntityType string
	EntityID   string
	Action     domain.Action
	Payload    json.RawMessage
	Actor      string
}

func (s *Service) Submit(ctx context.Context, in SubmitInput) (*domain.Change, error) {
	if in.Action == domain.ActionCreate {
		in.EntityID = uuid.NewString()
	}
	payload, err := s.normalize(in.EntityType, in.Action, in.Payload)
	if err != nil {
		return nil, err
	}
	in.Payload = payload
	if in.Action == domain.ActionCreate {
		revived, err := s.revived(ctx, in.EntityType, in.Payload)
		if err != nil {
			return nil, err
		}
		if revived != "" {
			in.EntityID = revived
		}
	}
	before, title, err := s.dryRun(ctx, in.EntityType, in.Action, in.EntityID, in.Payload)
	if err != nil {
		return nil, err
	}
	var c *domain.Change
	err = s.store.InTx(ctx, func(repo domain.Repository, q db.Querier) error {
		c, err = repo.LockOpen(ctx, in.EntityType, in.EntityID)
		if err != nil {
			return err
		}
		event := "edited"
		if c == nil {
			event = "submitted"
			c = &domain.Change{EntityType: in.EntityType, EntityID: in.EntityID, RequestedBy: in.Actor}
		}
		if err := s.addContributors(ctx, q, c); err != nil {
			return err
		}
		if event == "edited" {
			if err := c.CheckAuthor(in.Actor); err != nil {
				return err
			}
		}
		c.Action, c.Payload, c.Before, c.Title = in.Action, in.Payload, before, title
		c.Submit(in.Actor)
		return save(ctx, repo, c, domain.Event{Name: event, Actor: in.Actor})
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Edit(ctx context.Context, id, actor string, version int, payload json.RawMessage) (*domain.Change, error) {
	current, err := s.find(ctx, s.store.Read(), id, false)
	if err != nil {
		return nil, err
	}
	if !current.Open() {
		return nil, domain.ErrNotPending
	}
	if current.Action != domain.ActionCreate && current.Action != domain.ActionUpdate {
		payload = nil
	}
	payload, err = s.normalize(current.EntityType, current.Action, payload)
	if err != nil {
		return nil, err
	}
	entityID := current.EntityID
	if current.Action == domain.ActionCreate {
		revived, err := s.revived(ctx, current.EntityType, payload)
		if err != nil {
			return nil, err
		}
		switch {
		case revived != "":
			entityID = revived
		case len(current.Before) > 0:
			entityID = uuid.NewString()
		}
	}
	before, title, err := s.dryRun(ctx, current.EntityType, current.Action, entityID, payload)
	if err != nil {
		return nil, err
	}
	return s.change(ctx, id, func(q db.Querier, c *domain.Change) (domain.Event, error) {
		switch {
		case !c.Open():
			return domain.Event{}, domain.ErrNotPending
		case c.Version != version:
			return domain.Event{}, domain.ErrVersionMismatch
		}
		c.EntityID, c.Payload, c.Before, c.Title = entityID, payload, before, title
		if err := s.addContributors(ctx, q, c); err != nil {
			return domain.Event{}, err
		}
		if err := c.CheckAuthor(actor); err != nil {
			return domain.Event{}, err
		}
		c.Submit(actor)
		return domain.Event{Name: "edited", Actor: actor}, nil
	})
}

func (s *Service) addContributors(ctx context.Context, q db.Querier, c *domain.Change) error {
	contributor, ok := s.modules[c.EntityType].(domain.Contributor)
	if !ok {
		return nil
	}
	ids, err := contributor.Contributors(ctx, q, c.EntityID)
	if err != nil {
		return err
	}
	c.AddAuthors(ids...)
	return nil
}

func (s *Service) revived(ctx context.Context, entityType string, payload json.RawMessage) (id string, err error) {
	r, ok := s.modules[entityType].(domain.Reviver)
	if !ok {
		return "", nil
	}
	err = s.store.InTx(ctx, func(_ domain.Repository, q db.Querier) error {
		id, err = r.Revives(ctx, q, payload)
		return err
	})
	return id, err
}

var errDryRun = errors.New("dry run")

func (s *Service) dryRun(ctx context.Context, entityType string, action domain.Action, entityID string, payload json.RawMessage) (json.RawMessage, string, error) {
	m, err := s.module(entityType)
	if err != nil {
		return nil, "", err
	}
	var before json.RawMessage
	var title string
	err = s.store.InTx(ctx, func(_ domain.Repository, q db.Querier) error {
		old, err := m.Snapshot(ctx, q, entityID)
		if err != nil {
			return err
		}
		if old != nil {
			before, title = old.Data, old.Title
		} else if action != domain.ActionCreate {
			return apperr.NewNotFoundError("nội dung")
		}
		if err := m.Apply(ctx, q, action, entityID, payload); err != nil {
			return applyError(err)
		}
		after, err := m.Snapshot(ctx, q, entityID)
		if err != nil {
			return err
		}
		if after != nil {
			title = after.Title
		}
		return errDryRun
	})
	if !errors.Is(err, errDryRun) {
		return nil, "", err
	}
	return before, title, nil
}

func save(ctx context.Context, repo domain.Repository, c *domain.Change, e domain.Event) error {
	if err := repo.Save(ctx, c); err != nil {
		return err
	}
	return repo.AddEvent(ctx, c.ID, e)
}
