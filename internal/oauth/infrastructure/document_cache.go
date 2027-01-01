package infrastructure

import (
	"context"
	"sync"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const (
	documentCacheTTL   = 10 * time.Minute
	maxCachedDocuments = 100
)

type cachedDocument struct {
	meta      domain.ClientMetadata
	expiresAt time.Time
}

type DocumentCache struct {
	source    domain.DocumentFetcher
	mu        sync.Mutex
	documents map[string]cachedDocument
}

var _ domain.DocumentFetcher = (*DocumentCache)(nil)

func NewDocumentCache(source domain.DocumentFetcher) *DocumentCache {
	return &DocumentCache{source: source, documents: map[string]cachedDocument{}}
}

func (c *DocumentCache) Fetch(ctx context.Context, clientID string) (domain.ClientMetadata, error) {
	c.mu.Lock()
	cached, found := c.documents[clientID]
	c.mu.Unlock()
	if found && time.Now().Before(cached.expiresAt) {
		return cached.meta, nil
	}
	meta, err := c.source.Fetch(ctx, clientID)
	if err != nil {
		return domain.ClientMetadata{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.documents) >= maxCachedDocuments {
		clear(c.documents)
	}
	c.documents[clientID] = cachedDocument{meta: meta, expiresAt: time.Now().Add(documentCacheTTL)}
	return meta, nil
}
