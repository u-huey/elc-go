package domain

import (
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const (
	maxFound     = 20
	defaultFound = 10
)

var (
	ContentTypes = []string{
		"news", "page", "service", "project", "project_type", "product", "product_line", "brand", "category", "group",
		"attribute", "hp_page", "catalog_page", "branch", "contact", "faq", "review", "redirect", "redirect_release", "url", "lead",
	}
	FindTypes          = append(slices.Clone(ContentTypes), AccountType)
	typesWithoutStatus = []string{"redirect", "redirect_release", "url", "lead"}
	findStatuses       = []string{"", "all", "draft", "published", "deleted", "archived"}
)

type FindFilter struct {
	Type   string
	Query  string
	Status string
	Limit  int
}

type Found struct {
	Total int              `json:"total"`
	Items []map[string]any `json:"items"`
}

func (f FindFilter) Checked() (FindFilter, error) {
	f.Query = strings.TrimSpace(f.Query)
	if f.Limit == 0 {
		f.Limit = defaultFound
	}
	switch {
	case !slices.Contains(FindTypes, f.Type):
		return f, invalid("type phải là một trong: " + strings.Join(FindTypes, ", "))
	case f.Type == "lead" && f.Query != "":
		return f, invalid("khách liên hệ không tìm theo từ khoá, bỏ query")
	case f.Type == AccountType && f.Status != "":
		return f, invalid("account không nhận status")
	case !slices.Contains(findStatuses, f.Status):
		return f, invalid("status phải là draft, published, deleted, archived hoặc all")
	case f.Status == "archived" && f.Type != "product":
		return f, invalid("status archived chỉ dùng cho product")
	case slices.Contains(typesWithoutStatus, f.Type) && f.Status != "" && f.Status != "all" && !(f.Type == "redirect" && f.Status == "draft"):
		return f, invalid(f.Type + " không lọc theo status, bỏ status")
	case f.Limit < 1 || f.Limit > maxFound:
		return f, invalid("limit từ 1 đến 20")
	case len(f.Query) > 200:
		return f, invalid("query quá dài")
	}
	return f, nil
}

func invalid(message string) error {
	return apperr.NewValidationError(message, nil)
}
