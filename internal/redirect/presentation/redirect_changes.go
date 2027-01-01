package presentation

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"reflect"

	"github.com/google/uuid"

	changesdomain "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/redirect/application"
	"github.com/u-huey/elc-go/internal/redirect/domain"
	"github.com/u-huey/elc-go/internal/redirect/infrastructure"
)

const (
	ReleaseEntity     = "redirect_release"
	ReleaseID         = "00000000-0000-4000-8000-000000000002"
	URLDecisionEntity = "url_decision"
)

type ReleaseStore interface {
	domain.ReleaseRepository
	LockRelease(ctx context.Context) error
	DraftAuthors(ctx context.Context) ([]string, error)
	MarkDraftMCP(ctx context.Context, fromPath string) error
}

func NewReleaseStore(q db.Querier) ReleaseStore { return infrastructure.NewPostgresRepository(q) }

type ReleaseChanges struct {
	Repo func(db.Querier) ReleaseStore
}

type releaseRow struct {
	FromPath     string                `json:"from_path"`
	Action       string                `json:"action"`
	ToPath       string                `json:"to_path"`
	IsActive     bool                  `json:"is_active"`
	Note         string                `json:"note"`
	RestoredFrom *int64                `json:"restored_from"`
	DraftedBy    string                `json:"drafted_by"`
	Current      *domain.RedirectState `json:"current"`
	Via          string                `json:"via,omitempty"`
}

var releaseFields = changesdomain.JSONFields(reflect.TypeOf(publishRequest{}))

func (c ReleaseChanges) Snapshot(ctx context.Context, q db.Querier, _ string) (*changesdomain.Snapshot, error) {
	repo := c.Repo(q)
	if err := repo.LockRelease(ctx); err != nil {
		return nil, err
	}
	drafts, err := repo.ListDrafts(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]releaseRow, len(drafts))
	for i, d := range drafts {
		rows[i] = releaseRow{FromPath: d.FromPath, Action: string(d.Action), ToPath: d.ToPath, IsActive: d.IsActive,
			Note: d.Note, RestoredFrom: d.RestoredFrom, DraftedBy: d.DraftedBy}
		if d.Via == domain.DraftViaMCP {
			rows[i].Via = d.Via
		}
		current, err := repo.GetByFrom(ctx, d.FromPath)
		if err != nil {
			return nil, err
		}
		if current != nil {
			rows[i].Current = &domain.RedirectState{ToPath: current.ToPath(), IsActive: current.IsActive(),
				Source: string(current.Source()), Note: current.Note()}
		}
	}
	return changesdomain.Encode("Đưa nháp chuyển hướng lên", map[string][]releaseRow{"drafts": rows})
}

func (c ReleaseChanges) Contributors(ctx context.Context, q db.Querier, _ string) ([]string, error) {
	return c.Repo(q).DraftAuthors(ctx)
}

func (c ReleaseChanges) Normalize(_ changesdomain.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changesdomain.Canonical(payload, releaseFields)
}

func (c ReleaseChanges) Apply(ctx context.Context, q db.Querier, action changesdomain.Action, id string, payload json.RawMessage) error {
	if action != changesdomain.ActionUpdate || id != ReleaseID {
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
	var req publishRequest
	if err := changesdomain.Decode(payload, &req); err != nil {
		return err
	}
	_, err := application.PublishDraft(ctx, c.Repo(q), changesdomain.ActorFrom(ctx), req.Note, true)
	return err
}

type URLStore interface {
	domain.URLRepository
	LockURL(ctx context.Context, id string) (*domain.URL, error)
}

func NewURLStore(q db.Querier) URLStore { return infrastructure.NewPostgresRepository(q) }

type URLDecisionChanges struct {
	Repo func(db.Querier) URLStore
}

var urlDecisionFields = changesdomain.JSONFields(reflect.TypeOf(decisionRequest{}))

func URLDecisionID(path string) string {
	return uuid.UUID(md5.Sum([]byte(path))).String()
}

func (c URLDecisionChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changesdomain.Snapshot, error) {
	u, err := c.Repo(q).LockURL(ctx, id)
	if err != nil || u == nil {
		return nil, err
	}
	return changesdomain.Encode(u.Path, toURLResponse(u))
}

func (c URLDecisionChanges) Normalize(_ changesdomain.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changesdomain.Canonical(payload, urlDecisionFields)
}

func (c URLDecisionChanges) Apply(ctx context.Context, q db.Querier, action changesdomain.Action, id string, payload json.RawMessage) error {
	var req decisionRequest
	if err := changesdomain.Decode(payload, &req); err != nil {
		return err
	}
	if action != changesdomain.ActionUpdate || URLDecisionID(req.Path) != id {
		return apperr.NewValidationError("yêu cầu này chỉ quyết định cho đúng đường dẫn đã gửi", nil)
	}
	_, err := application.DecideURL(ctx, c.Repo(q), req.Path, domain.Decision(req.Decision), req.Note)
	return err
}
