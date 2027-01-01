package domain

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const factsField = "facts"

func ShapeProject(patch map[string]any, shown json.RawMessage) error {
	if day, sent := patch["completed_at"].(string); sent {
		patch["completed_at"] = day + "T00:00:00Z"
	}
	if items, sent := patch["categories"].([]any); sent {
		sorted, err := sortedCategories(items)
		if err != nil {
			return err
		}
		patch["categories"] = sorted
	}
	return nestFacts(patch, shown)
}

func sortedCategories(items []any) ([]any, error) {
	sorted := make([]any, len(items))
	for i, item := range items {
		sent, _ := item.(map[string]any)
		id, _ := sent["category_id"].(string)
		condition, _ := sent["condition"].(string)
		if id == "" || condition == "" {
			return nil, invalid(fmt.Sprintf("categories[%d]: cần category_id và condition (new, used)", i))
		}
		sorted[i] = map[string]any{"category_id": strings.ToLower(id), "condition": condition}
	}
	slices.SortFunc(sorted, func(a, b any) int {
		x, y := a.(map[string]any), b.(map[string]any)
		return cmp.Or(cmp.Compare(x["category_id"].(string), y["category_id"].(string)), cmp.Compare(x["condition"].(string), y["condition"].(string)))
	})
	return sorted, nil
}

func nestFacts(patch map[string]any, shown json.RawMessage) error {
	stored, err := decodeObject(shown)
	if err != nil {
		return err
	}
	facts, _ := stored[factsField].(map[string]any)
	if facts == nil {
		facts = map[string]any{}
	}
	for _, field := range projectFactFields {
		if value, sent := patch[field.Name]; sent {
			facts[field.Name] = value
			delete(patch, field.Name)
			patch[factsField] = facts
		}
	}
	return nil
}

func liftFacts(object map[string]any) {
	facts, ok := object[factsField].(map[string]any)
	if !ok {
		return
	}
	delete(object, factsField)
	for name, value := range facts {
		object[name] = value
	}
}
