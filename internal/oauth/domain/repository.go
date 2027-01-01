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
	IsStaff(ctx context.Context, userID string) (bool, error)
	AddRequest(ctx context.Context, request AuthRequest, ttl time.Duration, maxPending int) (id string, added bool, err error)
	PendingRequest(ctx context.Context, id string) (*PendingRequest, error)
	ApproveRequest(ctx context.Context, id, userID, codeHash string, codeTTL time.Duration) (*AuthRequest, error)
	DenyRequest(ctx context.Context, id, userID string) (*AuthRequest, error)
}

type TokenRepository interface {
	InTx(ctx context.Context, fn func(TokenRepository) error) error
	LockCode(ctx context.Context, codeHash string) (*IssuedCode, error)
	UseCode(ctx context.Context, codeHash, grantID string) error
	LockRefreshToken(ctx context.Context, tokenHash string) (*IssuedRefresh, error)
	UseRefreshToken(ctx context.Context, tokenHash string) error
	CreateGrant(ctx context.Context, grant Grant) (id string, err error)
	RevokeGrant(ctx context.Context, id string, reason RevokeReason) error
	AddToken(ctx context.Context, token Token) error
}

type ConnectionRepository interface {
	IsStaff(ctx context.Context, userID string) (bool, error)
	ConnectionsVisibleTo(ctx context.Context, viewerID string) ([]Connection, error)
	Disconnect(ctx context.Context, id, actorID string) (found bool, err error)
}

type DocumentFetcher interface {
	Fetch(ctx context.Context, clientID string) (ClientMetadata, error)
}

type Purger interface {
	Purge(ctx context.Context) error
}
