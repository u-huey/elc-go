package domain

import (
	"context"
	"time"
)

type Repository interface {
	CreateGrant(ctx context.Context, grant Grant) (id string, err error)
	RevokeGrant(ctx context.Context, id string, reason RevokeReason) error
	AddToken(ctx context.Context, token Token) error
	IdentityByAccessToken(ctx context.Context, tokenHash string) (*Identity, error)
	AddAudit(ctx context.Context, entry AuditEntry) error
}

type ClientRepository interface {
	AddRegisteredClient(ctx context.Context, client Client, maxUnused int) (added bool, err error)
	SaveDocumentClient(ctx context.Context, client Client) error
	FindClient(ctx context.Context, id string) (*Client, error)
}

type RequestRepository interface {
	AddRequest(ctx context.Context, request AuthRequest, ttl time.Duration, maxPending int) (id string, added bool, err error)
}

type DocumentFetcher interface {
	Fetch(ctx context.Context, clientID string) (ClientMetadata, error)
}

type Purger interface {
	Purge(ctx context.Context) error
}
