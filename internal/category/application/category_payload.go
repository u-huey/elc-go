package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/category/domain"
)

type GroupRefView struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	ImageURL        *string `json:"image_url"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`
	IsFeatured      bool    `json:"is_featured"`
	IsHidden        bool    `json:"is_hidden"`
	OrderIndex      int     `json:"order_index"`
}

type CategoryView struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	GroupID         *string         `json:"group_id"`
	Group           *GroupRefView   `json:"group"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	IsHidden        bool            `json:"is_hidden"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewCategoryView(c *domain.CategoryWithRelations, staff bool) CategoryView {
	var group *GroupRefView
	if c.Group != nil && (staff || !c.Group.Deleted) {
		group = &GroupRefView{
			ID:              c.Group.ID,
			Name:            c.Group.Name,
			Slug:            c.Group.Slug,
			ImageURL:        c.Group.ImageURL,
			MetaTitle:       c.Group.MetaTitle,
			MetaDescription: c.Group.MetaDescription,
			IsFeatured:      c.Group.IsFeatured,
			IsHidden:        c.Group.IsHidden,
			OrderIndex:      c.Group.OrderIndex,
		}
	}

	return CategoryView{
		ID:              c.ID(),
		Name:            c.Name(),
		Slug:            c.Slug(),
		GroupID:         c.GroupID(),
		Group:           group,
		ImageURL:        c.ImageURL(),
		MetaTitle:       c.MetaTitle(),
		MetaDescription: c.MetaDescription(),
		IsFeatured:      c.IsFeatured(),
		IsHidden:        c.IsHidden(),
		OrderIndex:      c.OrderIndex(),
		Content:         c.Content(),
		CreatedAt:       c.CreatedAt(),
		UpdatedAt:       c.UpdatedAt(),
		DeletedAt:       c.DeletedAt(),
	}
}

func NewCategoryViews(categories []*domain.CategoryWithRelations, staff bool) []CategoryView {
	result := make([]CategoryView, len(categories))
	for i, c := range categories {
		result[i] = NewCategoryView(c, staff)
	}
	return result
}

func newBareCategoryView(c *domain.Category) CategoryView {
	return NewCategoryView(&domain.CategoryWithRelations{Category: c}, true)
}

type CreateCategoryRequest struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	GroupID         *string         `json:"group_id"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	IsHidden        bool            `json:"is_hidden"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
}

type UpdateCategoryRequest struct {
	Name            *string         `json:"name"`
	Slug            *string         `json:"slug"`
	GroupID         *string         `json:"group_id"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      *bool           `json:"is_featured"`
	IsHidden        *bool           `json:"is_hidden"`
	OrderIndex      *int            `json:"order_index"`
	Content         json.RawMessage `json:"content"`
}

func toCreateCategoryInput(req CreateCategoryRequest) domain.CreateCategoryInput {
	return domain.CreateCategoryInput{
		Name:            req.Name,
		Slug:            req.Slug,
		GroupID:         req.GroupID,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}

func toUpdateCategoryInput(id string, req UpdateCategoryRequest) domain.UpdateCategoryInput {
	return domain.UpdateCategoryInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		GroupID:         req.GroupID,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}
