package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/platform/db"
)

type Snapshot struct {
	Title string
	Data  json.RawMessage
}

type Module interface {
	Snapshot(ctx context.Context, q db.Querier, entityID string) (*Snapshot, error)
	Apply(ctx context.Context, q db.Querier, action Action, entityID string, payload json.RawMessage) error
}

type Normalizer interface {
	Normalize(action Action, payload json.RawMessage) (json.RawMessage, error)
}

type Reviver interface {
	Revives(ctx context.Context, q db.Querier, payload json.RawMessage) (entityID string, err error)
}

type Contributor interface {
	Contributors(ctx context.Context, q db.Querier, entityID string) ([]string, error)
}

type actorKey struct{}

func WithActor(ctx context.Context, actor string) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

func ActorFrom(ctx context.Context) string {
	actor, _ := ctx.Value(actorKey{}).(string)
	return actor
}

type Event struct {
	Name      string
	Actor     string
	ActorName string
	Reason    string
	Via       Via
	At        time.Time
}

type Filter struct {
	Status     Status
	EntityType string
	EntityID   string
	Author     string
	Limit      int
	Offset     int
}

type Repository interface {
	Get(ctx context.Context, id string, lock bool) (*Change, error)
	LockOpen(ctx context.Context, entityType, entityID string) (*Change, error)
	Save(ctx context.Context, c *Change) error
	AddEvent(ctx context.Context, changeID string, e Event) error
	Events(ctx context.Context, changeID string) ([]Event, error)
	List(ctx context.Context, f Filter) ([]*Change, int, error)
	LockAuthor(ctx context.Context, userID string) error
	MCPUsage(ctx context.Context, userID string) (MCPUsage, error)
	CountDraftWrite(ctx context.Context, userID string) error
	OpenRequest(ctx context.Context, entityType, entityID string) (id, requestedBy string, err error)
	OpenCreateLike(ctx context.Context, userID, entityType string, key map[string]string, exceptID string) (id string, err error)
}

type Store interface {
	Read() Repository
	InTx(ctx context.Context, fn func(Repository, db.Querier) error) error
}

type Approvers interface {
	CanApprove(ctx context.Context, userID string) (bool, error)
}
