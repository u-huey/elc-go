package domain

import (
	"regexp"
	"strings"
)

const (
	untrustedPrefix = "untrusted_"
	untrustedLimit  = 300
	masked          = "[đã che]"
)

var (
	emailLike = regexp.MustCompile(`[^\s@<>(),;]+\s?[@＠]\s?[^\s@<>(),;]+`)
	phoneLike = regexp.MustCompile(`\+?\p{Nd}(?:[^\p{L}\p{Nd}]{0,3}\p{Nd}){7,}`)
)

func MaskPersonal(text string) string {
	return phoneLike.ReplaceAllString(emailLike.ReplaceAllString(text, masked), masked)
}

func Outgoing(fields map[string]any) map[string]any {
	kept := map[string]any{}
	for name, value := range fields {
		if text, ok := value.(string); ok && (name == "note" || strings.HasPrefix(name, untrustedPrefix)) {
			value = truncate(MaskPersonal(text), untrustedLimit)
		}
		if value = withoutEmpty(value); value != nil {
			kept[name] = value
		}
	}
	return kept
}

func withoutEmpty(value any) any {
	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
	case map[string]any:
		if kept := Outgoing(v); len(kept) > 0 {
			return kept
		}
		return nil
	case []any:
		kept := []any{}
		for _, item := range v {
			if item = withoutEmpty(item); item != nil {
				kept = append(kept, item)
			}
		}
		if len(kept) == 0 {
			return nil
		}
		return kept
	}
	return value
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}
