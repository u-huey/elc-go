package application

import (
	"encoding/json"
	"maps"
	"strings"
)

func urlDecision(in Proposal, from startingPoint) (json.RawMessage, error) {
	if note, sent := in.Fields["note"].(string); sent && strings.TrimSpace(note) == "" {
		return nil, invalid("note: không xoá trắng được, bỏ trường này thì giữ ghi chú cũ")
	}
	sent := map[string]any{"path": in.ID}
	maps.Copy(sent, in.Fields)
	patch, err := json.Marshal(sent)
	if err != nil || from.open == nil {
		return patch, err
	}
	payload, err := overlay(from.open.Payload, patch)
	if err != nil {
		return nil, err
	}
	return payload, checkChanged(from.open.Payload, payload)
}
