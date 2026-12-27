package shorttitle

import (
	"strings"
	"unicode/utf8"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const Max = 40

func Normalize(v *string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > Max {
		return nil, apperr.NewValidationError("validation failed", map[string][]string{"shortTitle": {"shortTitle must be at most 40 characters"}})
	}
	return &trimmed, nil
}
