package richtext

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type node struct {
	Type  string `json:"type"`
	Attrs struct {
		Src any `json:"src"`
		Alt any `json:"alt"`
	} `json:"attrs"`
	Content []node `json:"content"`
}

func Validate(field string, body json.RawMessage) error {
	var text string
	if json.Unmarshal(body, &text) == nil && text != "" {
		return invalid(field, field+" phải là tài liệu trình soạn thảo, không nhận chuỗi")
	}
	var doc node
	_ = json.Unmarshal(body, &doc)
	if broken := imagesWithoutSrc(doc); len(broken) > 0 {
		return invalid(field, fmt.Sprintf("%s có %d ảnh thiếu đường dẫn (src), xoá hoặc chèn lại rồi lưu: %s",
			field, len(broken), strings.Join(broken, "; ")))
	}
	return nil
}

func imagesWithoutSrc(n node) []string {
	var broken []string
	if src, _ := n.Attrs.Src.(string); n.Type == "image" && strings.TrimSpace(src) == "" {
		alt, _ := n.Attrs.Alt.(string)
		if alt == "" {
			alt = "(ảnh không có mô tả)"
		}
		broken = append(broken, alt)
	}
	for _, child := range n.Content {
		broken = append(broken, imagesWithoutSrc(child)...)
	}
	return broken
}

func invalid(field, message string) error {
	return apperr.NewValidationError("validation failed", map[string][]string{field: {message}})
}
