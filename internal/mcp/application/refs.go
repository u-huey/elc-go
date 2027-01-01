package application

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
)

var checkedRefs = map[string]map[string]string{
	"product":      {"category_id": "category", "brand_id": "brand"},
	"project_type": {"category_ids": "category"},
	"attribute":    {"category_ids": "category"},
}

func (p Proposer) checkRefs(ctx context.Context, contentType string, shown, payload json.RawMessage) error {
	for field, target := range checkedRefs[contentType] {
		had, err := idsAt(shown, field)
		if err != nil {
			return err
		}
		ids, err := idsAt(payload, field)
		if err != nil {
			return err
		}
		added := slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(had, id) })
		gone, err := infrastructure.NotAlive(ctx, p.DB, target, added)
		if err != nil {
			return err
		}
		if len(gone) > 0 {
			return invalid(field + ": " + target + " không có hoặc đã xoá: " + strings.Join(gone, ", "))
		}
	}
	return nil
}

func idsAt(data json.RawMessage, field string) ([]string, error) {
	var item map[string]any
	if len(data) > 0 {
		if err := json.Unmarshal(data, &item); err != nil {
			return nil, err
		}
	}
	if id, ok := item[field].(string); ok && id != "" {
		return []string{id}, nil
	}
	return texts(item[field]), nil
}
