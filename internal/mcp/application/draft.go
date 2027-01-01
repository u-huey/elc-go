package application

import (
	"context"
	"encoding/json"
	"maps"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

func (p Proposer) create(ctx context.Context, in Proposal, from startingPoint) (json.RawMessage, error) {
	var old json.RawMessage
	if from.open != nil {
		old = from.open.Payload
	}
	patch, err := p.patch(old, in, from.open != nil)
	if err != nil {
		return nil, err
	}
	payload, err := overlay(old, patch)
	if err != nil {
		return nil, err
	}
	if from.open != nil {
		if err := checkChanged(old, payload); err != nil {
			return nil, err
		}
	}
	if in.Type == "faq" {
		err = p.checkOwner(ctx, payload)
	}
	return payload, err
}

func (p Proposer) update(rule domain.WriteRule, in Proposal, from startingPoint) (json.RawMessage, error) {
	old, shown := from.current, from.current
	if from.open != nil {
		var err error
		old = from.open.Payload
		if shown, err = overlay(from.current, old); err != nil {
			return nil, err
		}
	}
	patch, err := p.patch(shown, in, from.open != nil)
	if err != nil {
		return nil, err
	}
	payload, err := p.Changes.Merge(rule.Entity, rule.Action, old, patch)
	if err != nil {
		return nil, err
	}
	if err := checkChanged(shown, payload); err != nil {
		return nil, err
	}
	return payload, checkChanged(from.current, payload)
}

func createKey(contentType string, payload json.RawMessage) (map[string]string, error) {
	var item struct {
		Slug      string `json:"slug"`
		Code      string `json:"code"`
		OwnerType string `json:"owner_type"`
		OwnerID   string `json:"owner_id"`
		Question  string `json:"question"`
	}
	if err := json.Unmarshal(payload, &item); err != nil {
		return nil, err
	}
	switch contentType {
	case "faq":
		return map[string]string{"owner_type": item.OwnerType, "owner_id": item.OwnerID, "question": item.Question}, nil
	case "attribute":
		return map[string]string{"code": item.Code}, nil
	}
	return map[string]string{"slug": item.Slug}, nil
}

func checkChanged(old, payload json.RawMessage) error {
	changed, err := domain.DiffChange(old, payload)
	if err == nil && len(changed) == 0 {
		return errNoChange
	}
	return err
}

func (p Proposer) patch(shown json.RawMessage, in Proposal, editsOpen bool) (json.RawMessage, error) {
	patch := map[string]any{}
	maps.Copy(patch, in.Fields)
	if images, sent := patch["images"]; sent {
		if err := domain.CompleteImages(images, shown, p.ImageBase); err != nil {
			return nil, err
		}
	}
	if err := domain.CheckImageURLs(in.Type, patch, shown, p.ImageBase); err != nil {
		return nil, err
	}
	domain.NullClearedIDs(in.Type, patch)
	body, err := p.article(shown, in, editsOpen)
	if err != nil {
		return nil, invalid("bài viết: " + err.Error())
	}
	if body != nil {
		patch["content"] = body
	}
	return json.Marshal(patch)
}

func (p Proposer) article(shown json.RawMessage, in Proposal, editsOpen bool) (json.RawMessage, error) {
	if in.Body != "" {
		return domain.BodyFromMarkdown(in.Body, p.ImageBase)
	}
	if len(in.BodyEdits) == 0 {
		return nil, nil
	}
	var item struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(shown, &item); err != nil {
		return nil, err
	}
	if editsOpen {
		if err := domain.CheckMaskedBlocks(item.Content, in.BodyEdits); err != nil {
			return nil, err
		}
	}
	return domain.ApplyBodyEdits(item.Content, in.BodyEdits, p.ImageBase)
}

func overlay(base, patch json.RawMessage) (json.RawMessage, error) {
	merged := map[string]json.RawMessage{}
	for _, layer := range []json.RawMessage{base, patch} {
		if len(layer) == 0 {
			continue
		}
		if err := json.Unmarshal(layer, &merged); err != nil {
			return nil, err
		}
	}
	return json.Marshal(merged)
}
