package application

import (
	"context"
	"crypto/rand"
	"net/http"
	"strings"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const maxUnusedClients = 1000

type Clients struct {
	repo      domain.ClientRepository
	documents domain.DocumentFetcher
}

func NewClients(repo domain.ClientRepository, documents domain.DocumentFetcher) *Clients {
	return &Clients{repo: repo, documents: documents}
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

func (c *Clients) Resolve(ctx context.Context, clientID string) (domain.Client, error) {
	if strings.HasPrefix(clientID, "https://") {
		return c.resolveDocument(ctx, clientID)
	}
	client, err := c.repo.FindClient(ctx, clientID)
	if err != nil {
		return domain.Client{}, err
	}
	if client == nil {
		return domain.Client{}, domain.InvalidClient("unknown client_id")
	}
	return *client, nil
}

func (c *Clients) resolveDocument(ctx context.Context, clientID string) (domain.Client, error) {
	meta, err := c.documents.Fetch(ctx, clientID)
	if err != nil {
		return domain.Client{}, err
	}
	client, err := domain.NewDocumentClient(clientID, meta)
	if err != nil {
		return domain.Client{}, err
	}
	return client, c.repo.SaveDocumentClient(ctx, client)
}
