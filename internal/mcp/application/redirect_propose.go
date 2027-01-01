package application

import (
	"context"
	"encoding/json"
	"strings"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

func (p Proposer) ProposeRedirect(ctx context.Context, actor, role string, in Proposal) (DraftedRedirect, error) {
	rule, err := domain.FindWriteRule(in.Type, in.Action, role)
	if err != nil {
		return DraftedRedirect{}, err
	}
	readAt, err := in.check(rule)
	if err != nil {
		return DraftedRedirect{}, err
	}
	from, _ := in.Fields["from_path"].(string)
	return p.DraftRedirect(ctx, actor, RedirectEdit{
		Action: rule.Action, ID: strings.ToLower(in.ID), FromPath: from, ReadAt: readAt,
		ToPath: sent[string](in.Fields, "to_path"), Note: sent[string](in.Fields, "note"), IsActive: sent[bool](in.Fields, "is_active"),
	})
}

func sent[T any](fields map[string]any, name string) *T {
	if value, ok := fields[name].(T); ok {
		return &value
	}
	return nil
}

func newRelease(in Proposal, from startingPoint, guard *changesapplication.Guard) (json.RawMessage, error) {
	if in.ID != redirect.ReleaseID {
		return nil, invalid("id: lấy từ find type redirect_release")
	}
	digest, err := changes.Digest(from.current)
	if err != nil {
		return nil, err
	}
	guard.ExpectedDraft, _ = in.Fields["expected_draft"].(string)
	if digest != guard.ExpectedDraft {
		return nil, changes.ErrStaleBase
	}
	patch := map[string]any{}
	if note, ok := in.Fields["note"]; ok {
		patch["note"] = note
	}
	payload, err := json.Marshal(patch)
	if err != nil || from.open == nil {
		return payload, err
	}
	if payload, err = overlay(from.open.Payload, payload); err != nil {
		return nil, err
	}
	return payload, checkChanged(from.open.Payload, payload)
}
