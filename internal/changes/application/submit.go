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
	before, title, err := s.dryRun(ctx, in.EntityType, in.Action, in.EntityID, in.Payload)
	if err != nil {
		return nil, err
	}
	var c *domain.Change
	err = s.store.InTx(ctx, func(repo domain.Repository, _ db.Querier) error {
		c, err = repo.LockOpen(ctx, in.EntityType, in.EntityID)
		if err != nil {
			return err
		}
		event := "edited"
		if c == nil {
			event = "submitted"
			c = &domain.Change{EntityType: in.EntityType, EntityID: in.EntityID, RequestedBy: in.Actor}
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
	before, title, err := s.dryRun(ctx, current.EntityType, current.Action, current.EntityID, payload)
	if err != nil {
		return nil, err
	}
	return s.change(ctx, id, func(_ db.Querier, c *domain.Change) (domain.Event, error) {
		switch {
		case !c.Open():
			return domain.Event{}, domain.ErrNotPending
		case c.Version != version:
			return domain.Event{}, domain.ErrVersionMismatch
		}
		c.Payload, c.Before, c.Title = payload, before, title
		c.Submit(actor)
		return domain.Event{Name: "edited", Actor: actor}, nil
	})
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
