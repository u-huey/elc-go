package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/product/domain"
)

type CatalogPageView struct {
	Content         json.RawMessage `json:"content"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func NewCatalogPageView(p *domain.CatalogPage) CatalogPageView {
	return CatalogPageView{
		Content: p.Content(), MetaTitle: p.MetaTitle(), MetaDescription: p.MetaDescription(),
		UpdatedAt: p.UpdatedAt(),
	}
}

type UpdateCatalogPageRequest struct {
	Content         json.RawMessage `json:"content"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
}
