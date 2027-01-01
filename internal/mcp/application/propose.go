package application

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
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
	readAt, err := in.check(rule)
	if err != nil {
		return nil, err
	}
	in.ID, in.Fields = strings.ToLower(in.ID), domain.LowerIDs(in.Type, in.Fields)
	guard := &changesapplication.Guard{ExpectedUpdatedAt: readAt}
	payload, err := p.payload(ctx, rule, in, guard)
	if err != nil {
		return nil, err
	}
	change, err := p.Changes.Submit(ctx, changesapplication.SubmitInput{
		EntityType: rule.Entity, EntityID: in.ID, Action: rule.Action, Payload: payload, Actor: actor,
		Via: changes.ViaMCP, Guard: guard,
	})
	return change, p.explain(ctx, err)
}

func (p Proposer) payload(ctx context.Context, rule domain.WriteRule, in Proposal, guard *changesapplication.Guard) (payload json.RawMessage, err error) {
	switch rule.Name {
	case domain.ActionReorder:
		payload, guard.ExpectedIDs, err = p.newOrder(ctx, in)
		return payload, err
	case string(changes.ActionUpdate):
		return p.update(ctx, rule, in, guard.ExpectedUpdatedAt)
	case string(changes.ActionCreate):
		if in.Type == "faq" {
			if err := p.checkOwner(ctx, in.Fields); err != nil {
				return nil, err
			}
		}
		return p.draft(nil, in)
	case string(changes.ActionDelete):
		if in.Type == "faq" {
			return nil, p.confirmQuestion(ctx, in)
		}
	}
	return nil, nil
}

func (p Proposer) update(ctx context.Context, rule domain.WriteRule, in Proposal, readAt time.Time) (json.RawMessage, error) {
	current, err := p.Changes.Current(ctx, rule.Entity, in.ID)
	if err != nil {
		return nil, err
	}
	if err := checkReadAt(current.Data, readAt); err != nil {
		return nil, err
	}
	patch, err := p.draft(current.Data, in)
	if err != nil {
		return nil, err
	}
	payload, err := p.Changes.Merge(rule.Entity, rule.Action, current.Data, patch)
	if err != nil {
		return nil, err
	}
	changed, err := domain.DiffChange(current.Data, payload)
	if err == nil && len(changed) == 0 {
		err = errNoChange
	}
	return payload, err
}

func (p Proposer) draft(base json.RawMessage, in Proposal) (json.RawMessage, error) {
	patch := map[string]any{}
	maps.Copy(patch, in.Fields)
	if images, sent := patch["images"]; sent {
		if err := domain.CompleteImages(images, base, p.ImageBase); err != nil {
			return nil, err
		}
	}
	if patch["category_id"] == "" {
		patch["category_id"] = nil
	}
	body, err := p.article(base, in)
	if err != nil {
		return nil, invalid("bài viết: " + err.Error())
	}
	if body != nil {
		patch["content"] = body
	}
	return json.Marshal(patch)
}

func (p Proposer) article(base json.RawMessage, in Proposal) (json.RawMessage, error) {
	if in.Body != "" {
		return domain.BodyFromMarkdown(in.Body, p.ImageBase)
	}
	if len(in.BodyEdits) == 0 {
		return nil, nil
	}
	var item struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(base, &item); err != nil {
		return nil, err
	}
	return domain.ApplyBodyEdits(item.Content, in.BodyEdits, p.ImageBase)
}

func checkReadAt(current json.RawMessage, readAt time.Time) error {
	var item struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	if err := json.Unmarshal(current, &item); err != nil {
		return err
	}
	if !item.UpdatedAt.Equal(readAt) {
		return changes.ErrStaleBase
	}
	return nil
}

func (p Proposer) explain(ctx context.Context, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && strings.HasPrefix(pgErr.Code, "22") {
		return invalid("có giá trị database không nhận được, kiểm lại độ dài và ký tự lạ")
	}
	var holder changes.OpenBy
	if !errors.As(err, &holder) {
		return err
	}
	staff, staffErr := infrastructure.StaffByID(ctx, p.DB, []string{string(holder)})
	if staffErr != nil {
		return staffErr
	}
	name := domain.MaskEmails(staff[string(holder)].Name)
	return &apperr.AppError{Status: http.StatusConflict, Code: "OPEN_BY_OTHER", Message: "nội dung này đang có yêu cầu của " + name + " chờ xử lý"}
}
