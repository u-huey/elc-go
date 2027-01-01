package domain

import (
	"encoding/json"
	"slices"
)

func KeepIDOrder(contentType string, patch map[string]any, versions ...json.RawMessage) error {
	for _, version := range versions {
		stored, err := decodeObject(version)
		if err != nil {
			return err
		}
		for _, field := range writeFields[contentType] {
			sent, isSent := patch[field.Name].([]any)
			listed, isListed := stored[field.Name].([]any)
			if field.Kind == "id[]" && isSent && isListed && sameIDs(sent, listed) {
				patch[field.Name] = listed
			}
		}
	}
	return nil
}

func sameIDs(a, b []any) bool {
	return slices.Equal(sortedTexts(a), sortedTexts(b))
}

func sortedTexts(items []any) []string {
	texts := make([]string, len(items))
	for i, item := range items {
		texts[i], _ = item.(string)
	}
	slices.Sort(texts)
	return texts
}
