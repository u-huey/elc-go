package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/brand/domain"
)

type BrandView struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	LogoURL         string          `json:"logo_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	WarrantyPolicy  *string         `json:"warranty_policy"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewBrandView(b *domain.Brand) BrandView {
	return BrandView{
		ID:              b.ID(),
		Name:            b.Name(),
		Slug:            b.Slug(),
		LogoURL:         b.LogoURL(),
		MetaTitle:       b.MetaTitle(),
		MetaDescription: b.MetaDescription(),
		IsFeatured:      b.IsFeatured(),
		OrderIndex:      b.OrderIndex(),
		Content:         b.Content(),
		WarrantyPolicy:  b.WarrantyPolicy(),
		CreatedAt:       b.CreatedAt(),
		UpdatedAt:       b.UpdatedAt(),
		DeletedAt:       b.DeletedAt(),
	}
}

func NewBrandViews(brands []*domain.Brand) []BrandView {
	result := make([]BrandView, len(brands))
	for i, b := range brands {
		result[i] = NewBrandView(b)
	}
	return result
}

type CreateBrandRequest struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	LogoURL         string          `json:"logo_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	WarrantyPolicy  *string         `json:"warranty_policy,omitempty"`
}

type UpdateBrandRequest struct {
	Name            *string         `json:"name"`
	Slug            *string         `json:"slug"`
	LogoURL         *string         `json:"logo_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      *bool           `json:"is_featured"`
	OrderIndex      *int            `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	WarrantyPolicy  *string         `json:"warranty_policy"`
}

func toCreateBrandInput(req CreateBrandRequest) domain.CreateBrandInput {
	return domain.CreateBrandInput{
		Name:            req.Name,
		Slug:            req.Slug,
		LogoURL:         req.LogoURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		WarrantyPolicy:  req.WarrantyPolicy,
	}
}

func toUpdateBrandInput(id string, req UpdateBrandRequest) domain.UpdateBrandInput {
	return domain.UpdateBrandInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		LogoURL:         req.LogoURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		WarrantyPolicy:  req.WarrantyPolicy,
	}
}
