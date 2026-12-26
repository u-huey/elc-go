package richtext

import (
	"encoding/json"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func Validate(field string, body json.RawMessage) error {
	var text string
	if json.Unmarshal(body, &text) != nil || text == "" {
		return nil
	}
	return apperr.NewValidationError("validation failed", map[string][]string{
		field: {field + " phải là tài liệu trình soạn thảo, không nhận chuỗi"},
	})
}
