package application

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

var errNoChange = &apperr.AppError{Status: http.StatusBadRequest, Code: "NO_CHANGE", Message: "không có gì khác bản hiện tại"}

type Proposer struct {
	Changes   *changesapplication.Service
	DB        db.Querier
	ImageBase string
}

func (p Proposer) Propose(ctx context.Context, actor, role string, in Proposal) (*changes.Change, error) {
	rule, err := domain.FindWriteRule(in.Type, in.Action, role)
	if err != nil {
		return nil, err
	}
	if err := domain.CheckVariantRemoval(role, in.Fields); err != nil {
		return nil, err
	}
	readAt, err := in.check(rule)
	if err != nil {
		return nil, err
	}
	in.ChangeID, in.Fields = strings.ToLower(in.ChangeID), domain.NormalizeIDs(in.Type, in.Fields)
	submit := changesapplication.SubmitInput{
		EntityType: rule.Entity, EntityID: domain.EntityID(in.Type, in.ID), Action: rule.Action, Actor: actor, Via: changes.ViaMCP,
		Guard: &changesapplication.Guard{ChangeID: in.ChangeID, Version: in.Version, ExpectedUpdatedAt: readAt},
	}
	from, err := p.start(ctx, rule, submit)
	if err != nil {
		return nil, err
	}
	if submit.Payload, err = p.payload(ctx, rule, in, from, submit.Guard); err != nil {
		return nil, err
	}
	change, err := p.Changes.Submit(ctx, submit)
	return change, Explain(ctx, p.DB, err)
}

type startingPoint struct {
	open    *changes.Change
	current json.RawMessage
}

func (p Proposer) start(ctx context.Context, rule domain.WriteRule, submit changesapplication.SubmitInput) (from startingPoint, err error) {
	if submit.Guard.ChangeID != "" {
		if from.open, err = p.Changes.Editable(ctx, submit); err != nil {
			return from, err
		}
		from.current = from.open.Before
	} else if rule.Action != changes.ActionCreate {
		current, err := p.Changes.Current(ctx, rule.Entity, submit.EntityID)
		if err != nil {
			return from, err
		}
		from.current = current.Data
	}
	if rule.Action == changes.ActionCreate || rule.Name == domain.ActionReorder || rule.Entity == domain.TypeRelease {
		return from, nil
	}
	return from, checkReadAt(from.current, submit.Guard.ExpectedUpdatedAt)
}

func (p Proposer) payload(ctx context.Context, rule domain.WriteRule, in Proposal, from startingPoint, guard *changesapplication.Guard) (payload json.RawMessage, err error) {
	if in.Type == domain.URLType {
		return urlDecision(in, from)
	}
	if in.Type == domain.TypeRelease {
		return newRelease(in, from, guard)
	}
	switch rule.Name {
	case string(changes.ActionCreate):
		if payload, err = p.create(ctx, in, from); err == nil {
			guard.CreateKey, err = createKey(in.Type, payload)
		}
		return payload, err
	case string(changes.ActionUpdate):
		return p.update(ctx, rule, in, from)
	case domain.ActionReorder:
		payload, guard.ExpectedIDs, err = newOrder(in, from)
		return payload, err
	}
	if from.open != nil && from.open.Status == changes.StatusPending {
		return nil, errNoChange
	}
	return nil, confirmName(in, from.current)
}

func checkReadAt(current json.RawMessage, readAt time.Time) error {
	changedAt, err := changes.LastChangedAt(current)
	if err != nil {
		return err
	}
	if changedAt == nil || !changedAt.Equal(readAt) {
		return changes.ErrStaleBase
	}
	return nil
}

func Explain(ctx context.Context, q db.Querier, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && strings.HasPrefix(pgErr.Code, "22") {
		return invalid("có giá trị database không nhận được, kiểm lại độ dài và ký tự lạ")
	}
	var holder changes.OpenBy
	if !errors.As(err, &holder) {
		return err
	}
	return heldBy(ctx, q, string(holder), "nội dung này đang có yêu cầu chờ xử lý của ")
}

func heldBy(ctx context.Context, q db.Querier, holder, what string) error {
	staff, err := infrastructure.StaffByID(ctx, q, []string{holder})
	if err != nil {
		return err
	}
	return &apperr.AppError{Status: http.StatusConflict, Code: "OPEN_BY_OTHER", Message: what + domain.MaskEmails(staff[holder].Name)}
}
