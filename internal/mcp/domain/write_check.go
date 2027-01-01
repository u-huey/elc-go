package domain

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

var objectKeys = map[string]map[string]string{
	"image":            {"url": "text", "alt": "text", "caption": "text"},
	"project_image":    {"url": "text", "alt": "text", "caption": "text", "role": "text"},
	"project_category": {"category_id": "id", "condition": "text"},
	"attribute_value":  {attributeIDKey: "id", "remove": "boolean", "value_text": "text", "value_number": "number", "value_boolean": "boolean", "value_options": "text[]"},
	"variant":          VariantKeys,
	"option_selection": {"option_name": "text", "value": "text"},
	"component":        {"mpn": "text", "quantity": "integer", "role": "text"},
	"product_option":   {"name": "text", "values": "text[]"},
	"brief_field":      {"key": "text", "label": "text", "kind": "text", "unit": "text", "options": "text[]"},
}

func CheckFields(contentType, action string, sent map[string]any) error {
	fields := writeFields[contentType]
	for _, name := range slices.Sorted(maps.Keys(sent)) {
		i := slices.IndexFunc(fields, func(f WriteField) bool { return f.Name == name })
		if i < 0 || !slices.Contains(fields[i].Actions, action) {
			return invalid(fmt.Sprintf("%s: %s %s không nhận trường này, dùng describe để xem", name, action, contentType))
		}
		if fields[i].clearable() && action == actionUpdate && sent[name] == "" {
			continue
		}
		if err := checkKind(name, fields[i].Kind, sent[name]); err != nil {
			return err
		}
	}
	return nil
}

func CheckRequired(contentType, action string, sent map[string]any) error {
	for _, field := range writeFields[contentType] {
		if _, ok := sent[field.Name]; !ok && slices.Contains(field.RequiredFor, action) {
			return invalid(field.Name + ": thiếu trường bắt buộc")
		}
	}
	return nil
}

func checkKind(path, kind string, value any) error {
	if value == nil {
		return invalid(path + `: không nhận null, muốn xoá trắng thì gửi "" hoặc []`)
	}
	if itemKind, isList := strings.CutSuffix(kind, "[]"); isList {
		items, ok := value.([]any)
		if !ok {
			return invalid(path + ": phải là danh sách")
		}
		for i, item := range items {
			if err := checkKind(fmt.Sprintf("%s[%d]", path, i), itemKind, item); err != nil {
				return err
			}
		}
		return nil
	}
	if keys, isObject := objectKeys[kind]; isObject {
		return checkObject(path, keys, value)
	}
	if !matchesKind(kind, value) {
		return invalid(fmt.Sprintf("%s: phải là %s hợp lệ", path, kind))
	}
	return nil
}

func checkObject(path string, keys map[string]string, value any) error {
	object, ok := value.(map[string]any)
	if !ok {
		return invalid(path + ": phải là object")
	}
	for _, key := range slices.Sorted(maps.Keys(object)) {
		kind, known := keys[key]
		if !known {
			return invalid(path + "." + key + ": trường lạ")
		}
		if err := checkKind(path+"."+key, kind, object[key]); err != nil {
			return err
		}
	}
	return nil
}

func matchesKind(kind string, value any) bool {
	if plain, blankable := strings.CutSuffix(kind, " or blank"); blankable {
		return value == "" || matchesKind(plain, value)
	}
	text, isText := value.(string)
	switch kind {
	case "text", imageURLKind:
		return isText && !strings.ContainsRune(text, 0)
	case "id":
		return isText && IsID(text)
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "number":
		_, ok := value.(float64)
		return ok
	case "date":
		_, err := time.Parse(time.DateOnly, text)
		return isText && err == nil
	case "money":
		number, ok := value.(float64)
		return ok && number == math.Trunc(number) && number >= 0 && number < 1e15
	case "integer":
		number, ok := value.(float64)
		return ok && number == math.Trunc(number) && math.Abs(number) <= math.MaxInt32
	}
	return false
}

func IsID(text string) bool {
	return len(text) == 36 && uuid.Validate(text) == nil
}

func WithoutCleared(contentType string, sent map[string]any) map[string]any {
	kept := maps.Clone(sent)
	for _, field := range writeFields[contentType] {
		if field.clearable() && kept[field.Name] == "" {
			delete(kept, field.Name)
		}
	}
	return kept
}

func NullCleared(contentType string, patch map[string]any) {
	for _, field := range writeFields[contentType] {
		if field.clearable() && patch[field.Name] == "" {
			patch[field.Name] = nil
		}
	}
}

func NormalizeIDs(contentType string, sent map[string]any) map[string]any {
	lowered := maps.Clone(sent)
	for _, field := range writeFields[contentType] {
		switch value := sent[field.Name].(type) {
		case string:
			if field.Kind == "id" {
				lowered[field.Name] = strings.ToLower(value)
			}
		case []any:
			if field.Kind == "id[]" {
				ids := make([]any, len(value))
				for i, id := range value {
					text, _ := id.(string)
					ids[i] = strings.ToLower(text)
				}
				if !slices.Contains(field.Actions, ActionReorder) {
					slices.SortFunc(ids, func(a, b any) int { return strings.Compare(a.(string), b.(string)) })
					ids = slices.Compact(ids)
				}
				lowered[field.Name] = ids
			}
		}
	}
	return lowered
}
