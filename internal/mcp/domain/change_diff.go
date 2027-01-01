package domain

import (
	"encoding/json"
	"maps"
	"reflect"
	"regexp"
	"slices"
)

const (
	maxValueRunes   = 500
	maxQuoteRunes   = 300
	contextRunes    = 100
	quoteField      = "testimonial_quote"
	secretPriceKey  = "cost_price"
	hiddenValueNote = "yêu cầu có gửi giá trị ẩn"
)

var (
	hiddenKeys         = []string{secretPriceKey, "client_name", "client_consent_note", "testimonial_author", "drafted_by", "cropVariants"}
	changeEmailPattern = regexp.MustCompile(`[\p{L}\p{N}._%+-]+@[\p{L}\p{N}.-]+\.\p{L}{2,}`)
	changePhonePattern = regexp.MustCompile(`(?:\+84|\(0|\b84|\b0)(?:[ .\-()]{0,2}\d){8,10}\b`)
)

type FieldChange struct {
	Field           string `json:"field"`
	Before          any    `json:"before,omitempty"`
	After           any    `json:"after,omitempty"`
	UntrustedBefore any    `json:"untrusted_before,omitempty"`
	UntrustedAfter  any    `json:"untrusted_after,omitempty"`
	Truncated       bool   `json:"truncated,omitempty"`
	HiddenChange    bool   `json:"hidden_change,omitempty"`
	Note            string `json:"note,omitempty"`
}

func DiffChange(before, payload json.RawMessage) ([]FieldChange, error) {
	old, err := decodeObject(before)
	if err != nil {
		return nil, err
	}
	sent, err := decodeObject(payload)
	if err != nil {
		return nil, err
	}
	if drafts, ok := old["drafts"]; ok && sent["drafts"] == nil {
		sent["drafts"], old["drafts"] = drafts, nil
	}
	fields := []FieldChange{}
	for _, name := range slices.Sorted(maps.Keys(sent)) {
		if change, changed := compareField(name, old[name], sent[name]); changed {
			fields = append(fields, change)
		}
	}
	return fields, nil
}

func compareField(name string, was, is any) (FieldChange, bool) {
	change := FieldChange{Field: name}
	if name == secretPriceKey || containsKey(is, secretPriceKey) {
		change.Note = hiddenValueNote
	}
	if change.Note == "" && same(was, is) {
		return change, false
	}
	if slices.Contains(hiddenKeys, name) {
		change.HiddenChange = true
		return change, true
	}
	was, is = scrub(was), scrub(is)
	limit := maxValueRunes
	if name == quoteField {
		was, is, limit = maskPhonesIn(was), maskPhonesIn(is), maxQuoteRunes
	}
	if same(was, is) {
		change.HiddenChange = true
		return change, true
	}
	was, is, change.Truncated = shorten(was, is, limit)
	if name == quoteField {
		change.UntrustedBefore, change.UntrustedAfter = was, is
	} else {
		change.Before, change.After = was, is
	}
	return change, true
}

func MaskEmails(text string) string {
	return changeEmailPattern.ReplaceAllString(text, "[email ẩn]")
}

func MaskContacts(text string) string {
	return changePhonePattern.ReplaceAllString(MaskEmails(text), "[SĐT ẩn]")
}

func CutText(text string, limit int) string {
	return window([]rune(text), 0, limit)
}

func decodeObject(raw json.RawMessage) (map[string]any, error) {
	object := map[string]any{}
	if len(raw) == 0 || string(raw) == "null" {
		return object, nil
	}
	return object, json.Unmarshal(raw, &object)
}

func scrub(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for _, key := range hiddenKeys {
			delete(v, key)
		}
		for key, item := range v {
			v[key] = scrub(item)
		}
	case []any:
		for i, item := range v {
			v[i] = scrub(item)
		}
	case string:
		return MaskEmails(v)
	}
	return value
}

func blank(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	}
	return false
}

func maskPhonesIn(value any) any {
	if text, isText := value.(string); isText {
		return MaskContacts(text)
	}
	return value
}

func containsKey(value any, key string) bool {
	switch v := value.(type) {
	case map[string]any:
		if _, ok := v[key]; ok {
			return true
		}
		for _, item := range v {
			if containsKey(item, key) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, func(item any) bool { return containsKey(item, key) })
	}
	return false
}

func same(was, is any) bool {
	return reflect.DeepEqual(was, is) || blank(was) && blank(is)
}

func shorten(was, is any, limit int) (any, any, bool) {
	old, sent := []rune(asText(was)), []rune(asText(is))
	if len(old) <= limit && len(sent) <= limit {
		return was, is, false
	}
	first := 0
	for first < len(old) && first < len(sent) && old[first] == sent[first] {
		first++
	}
	start := max(0, first-contextRunes)
	cut := func(value any, text []rune) any {
		if value == nil {
			return nil
		}
		return window(text, start, limit)
	}
	return cut(was, old), cut(is, sent), true
}

func asText(value any) string {
	if text, isText := value.(string); isText {
		return text
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(raw)
}

func window(text []rune, start, limit int) string {
	start = max(0, min(start, len(text)-limit))
	end := min(len(text), start+limit)
	out := string(text[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out
}
