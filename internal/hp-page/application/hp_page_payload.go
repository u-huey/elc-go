package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/hp-page/domain"
)

type HpPageView struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	ImageURL        string          `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	AttributeCode   *string         `json:"attribute_code"`
	AttributeValues []string        `json:"attribute_values"`
	CategoryIDs     []string        `json:"category_ids"`
	BrandIDs        []string        `json:"brand_ids"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewHpPageView(p *domain.HpPage) HpPageView {
	return HpPageView{
		ID:              p.ID(),
		Name:            p.Name(),
		Slug:            p.Slug(),
		ImageURL:        p.ImageURL(),
		MetaTitle:       p.MetaTitle(),
		MetaDescription: p.MetaDescription(),
		OrderIndex:      p.OrderIndex(),
		Content:         p.Content(),
		AttributeCode:   p.AttributeCode(),
		AttributeValues: p.AttributeValues(),
		CategoryIDs:     p.CategoryIDs(),
		BrandIDs:        p.BrandIDs(),
		CreatedAt:       p.CreatedAt(),
		UpdatedAt:       p.UpdatedAt(),
		DeletedAt:       p.DeletedAt(),
	}
}

func NewHpPageViews(pages []*domain.HpPage) []HpPageView {
	result := make([]HpPageView, len(pages))
	for i, p := range pages {
		result[i] = NewHpPageView(p)
	}
	return result
}

type CreateHpPageRequest struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	ImageURL        string          `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	AttributeCode   *string         `json:"attribute_code"`
	AttributeValues []string        `json:"attribute_values"`
	CategoryIDs     []string        `json:"category_ids"`
	BrandIDs        []string        `json:"brand_ids"`
}

type UpdateHpPageRequest struct {
	Name            *string         `json:"name"`
	Slug            *string         `json:"slug"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	OrderIndex      *int            `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	AttributeCode   *string         `json:"attribute_code"`
	AttributeValues []string        `json:"attribute_values"`
	CategoryIDs     []string        `json:"category_ids"`
	BrandIDs        []string        `json:"brand_ids"`
}

func toCreateHpPageInput(req CreateHpPageRequest) domain.CreateHpPageInput {
	return domain.CreateHpPageInput{
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		AttributeCode:   req.AttributeCode,
		AttributeValues: req.AttributeValues,
		CategoryIDs:     req.CategoryIDs,
		BrandIDs:        req.BrandIDs,
	}
}

func toUpdateHpPageInput(id string, req UpdateHpPageRequest) domain.UpdateHpPageInput {
	return domain.UpdateHpPageInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		AttributeCode:   req.AttributeCode,
		AttributeValues: req.AttributeValues,
		CategoryIDs:     req.CategoryIDs,
		BrandIDs:        req.BrandIDs,
	}
}
