package domain

import (
	"encoding/json"
	"time"
)

func LastChangedAt(snapshot json.RawMessage) (*time.Time, error) {
	var item struct {
		UpdatedAt *time.Time `json:"updated_at"`
		ChangedAt *time.Time `json:"changed_at"`
	}
	if err := json.Unmarshal(snapshot, &item); err != nil {
		return nil, err
	}
	if item.UpdatedAt != nil {
		return item.UpdatedAt, nil
	}
	return item.ChangedAt, nil
}
