package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Connections struct {
	repo domain.ConnectionRepository
}

func NewConnections(repo domain.ConnectionRepository) *Connections {
	return &Connections{repo: repo}
}

func (c *Connections) List(ctx context.Context, viewerID string) ([]domain.Connection, error) {
	if err := requireStaff(ctx, c.repo, viewerID); err != nil {
		return nil, err
	}
	return c.repo.ConnectionsVisibleTo(ctx, viewerID)
}

func (c *Connections) Disconnect(ctx context.Context, id, actorID string) error {
	if err := requireStaff(ctx, c.repo, actorID); err != nil {
		return err
	}
	found, err := c.repo.Disconnect(ctx, id, actorID)
	if err != nil {
		return err
	}
	if !found {
		return apperr.NewNotFoundError("connection")
	}
	return nil
}
