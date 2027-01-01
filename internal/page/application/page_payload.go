package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/page/domain"
)

type PageView struct {
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	ShortTitle      *string         `json:"short_title,omitempty"`
	TitleAlign      string          `json:"title_align"`
	Slug            string          `json:"slug"`
	Content         json.RawMessage `json:"content"`
	IsPublished     bool            `json:"is_published"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	OrderIndex      int             `json:"order_index"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewPageView(p *domain.Page) PageView {
	return PageView{
		ID:              p.ID(),
		Title:           p.Title(),
		ShortTitle:      p.ShortTitle(),
		TitleAlign:      p.TitleAlign(),
		Slug:            p.Slug(),
		Content:         p.Content(),
		IsPublished:     p.IsPublished(),
		MetaTitle:       p.MetaTitle(),
		MetaDescription: p.MetaDescription(),
		OrderIndex:      p.OrderIndex(),
		CreatedAt:       p.CreatedAt(),
		UpdatedAt:       p.UpdatedAt(),
		DeletedAt:       p.DeletedAt(),
	}
}

func NewPageViews(pages []*domain.Page) []PageView {
	result := make([]PageView, len(pages))
	for i, p := range pages {
		result[i] = NewPageView(p)
	}
	return result
}
