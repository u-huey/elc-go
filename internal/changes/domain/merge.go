package domain

import (
	"encoding/json"
	"maps"
)

type Merger interface {
	Module
	Merge(action Action, base, patch json.RawMessage) (json.RawMessage, error)
}

func MergePayload(n Normalizer, action Action, base, patch json.RawMessage) (json.RawMessage, error) {
	patch, err := n.Normalize(ActionUpdate, patch)
	if err != nil {
		return nil, err
	}
	var merged, sent map[string]json.RawMessage
	if err := Decode(base, &merged); err != nil {
		return nil, err
	}
	if err := Decode(patch, &sent); err != nil {
		return nil, err
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	maps.Copy(merged, sent)
	full, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	return n.Normalize(action, full)
}
