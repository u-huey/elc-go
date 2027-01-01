package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/group/domain"
)

type GroupView struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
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

func NewGroupView(g *domain.Group) GroupView {
	return GroupView{
		ID:              g.ID(),
		Name:            g.Name(),
		Slug:            g.Slug(),
		ImageURL:        g.ImageURL(),
		MetaTitle:       g.MetaTitle(),
		MetaDescription: g.MetaDescription(),
		IsFeatured:      g.IsFeatured(),
		IsHidden:        g.IsHidden(),
		OrderIndex:      g.OrderIndex(),
		Content:         g.Content(),
		CreatedAt:       g.CreatedAt(),
		UpdatedAt:       g.UpdatedAt(),
		DeletedAt:       g.DeletedAt(),
	}
}

func NewGroupViews(groups []*domain.Group) []GroupView {
	result := make([]GroupView, len(groups))
	for i, g := range groups {
		result[i] = NewGroupView(g)
	}
	return result
}

type CreateGroupRequest struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	IsHidden        bool            `json:"is_hidden"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
}

type UpdateGroupRequest struct {
	Name            *string         `json:"name"`
	Slug            *string         `json:"slug"`
	ImageURL        *string         `json:"image_url"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      *bool           `json:"is_featured"`
	IsHidden        *bool           `json:"is_hidden"`
	OrderIndex      *int            `json:"order_index"`
	Content         json.RawMessage `json:"content"`
}

func toCreateGroupInput(req CreateGroupRequest) domain.CreateGroupInput {
	return domain.CreateGroupInput{
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}

func toUpdateGroupInput(id string, req UpdateGroupRequest) domain.UpdateGroupInput {
	return domain.UpdateGroupInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		ImageURL:        req.ImageURL,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		IsHidden:        req.IsHidden,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
	}
}
