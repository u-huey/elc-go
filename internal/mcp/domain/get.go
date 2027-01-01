package domain

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxOpened      = 5
	maxBodyRunes   = 60_000
	BodyOmittedMsg = "bài vượt trần độ dài của một lần gọi; gọi get riêng id này để đọc"
)

var (
	Sections   = []string{"body", "seo", "images", "variants", "faqs"}
	sectionsOf = map[string][]string{
		"news": {"body", "seo", "images", "faqs"}, "page": {"body", "seo", "faqs"},
		"service": {"body", "seo", "images", "faqs"}, "project": {"body", "seo", "images", "faqs"},
		"project_type": {"body", "seo", "images"}, "product": Sections, "brand": {"body", "seo", "images", "faqs"},
		"category": {"body", "seo", "images", "faqs"}, "group": {"body", "seo", "images", "faqs"},
		"hp_page": {"body", "seo", "images", "faqs"}, "catalog_page": {"body", "seo"}, "branch": {"body", "seo", "images", "faqs"},
	}
)

type GetFilter struct {
	Type    string
	IDs     []string
	Include []string
}

type Opened struct {
	Items    []map[string]any `json:"items"`
	NotFound []string         `json:"not_found,omitempty"`
}

func (f GetFilter) Check() error {
	switch {
	case !slices.Contains(ContentTypes, f.Type):
		return invalid("type phải là một trong: " + strings.Join(ContentTypes, ", "))
	case len(f.IDs) < 1 || len(f.IDs) > maxOpened:
		return invalid("ids cần từ 1 đến 5 mục")
	}
	for _, section := range f.Include {
		if !slices.Contains(sectionsOf[f.Type], section) {
			return invalid(f.Type + " chỉ có include: " + strings.Join(sectionsOf[f.Type], ", "))
		}
	}
	return nil
}

type BodyBudget struct {
	used int
}

func (b *BodyBudget) Take(blocks []Block) bool {
	size := 0
	for _, block := range blocks {
		size += utf8.RuneCountInString(block.Markdown)
	}
	if b.used > 0 && b.used+size > maxBodyRunes {
		return false
	}
	b.used += size
	return true
}
