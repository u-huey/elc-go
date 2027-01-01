package application

import (
	"context"
	"crypto/rand"
	"net/http"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const maxUnusedClients = 1000

type Clients struct {
	repo domain.ClientRepository
}

func NewClients(repo domain.ClientRepository) *Clients {
	return &Clients{repo: repo}
}

func (c *Clients) Register(ctx context.Context, meta domain.ClientMetadata) (domain.Client, error) {
	client, err := domain.NewRegisteredClient(rand.Text(), meta)
	if err != nil {
		return domain.Client{}, err
	}
	added, err := c.repo.AddRegisteredClient(ctx, client, maxUnusedClients)
	if err != nil {
		return domain.Client{}, err
	}
	if !added {
		return domain.Client{}, domain.TemporarilyUnavailable(http.StatusServiceUnavailable)
	}
	return client, nil
}
