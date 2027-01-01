package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/project-type/domain"
)

type CategoryGroupRefView struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	ImageURL        *string `json:"image_url"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`
	IsFeatured      bool    `json:"is_featured"`
	OrderIndex      int     `json:"order_index"`
}

type CategoryRefView struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	GroupID         *string               `json:"group_id"`
	Slug            string                `json:"slug"`
	ImageURL        *string               `json:"image_url"`
	MetaTitle       *string               `json:"meta_title"`
	MetaDescription *string               `json:"meta_description"`
	IsFeatured      bool                  `json:"is_featured"`
	OrderIndex      int                   `json:"order_index"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	DeletedAt       *time.Time            `json:"deleted_at"`
	Group           *CategoryGroupRefView `json:"group"`
}

type ProjectTypeView struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Slug            string            `json:"slug"`
	Image           *string           `json:"image"`
	MetaTitle       *string           `json:"meta_title"`
	MetaDescription *string           `json:"meta_description"`
	IsFeatured      bool              `json:"is_featured"`
	OrderIndex      int               `json:"order_index"`
	Content         json.RawMessage   `json:"content"`
	Categories      []CategoryRefView `json:"categories"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	DeletedAt       *time.Time        `json:"deleted_at"`
}

func newCategoryRefView(c domain.CategoryRef, staff bool) CategoryRefView {
	var group *CategoryGroupRefView
	if c.Group != nil && (staff || !c.Group.Deleted) {
		group = &CategoryGroupRefView{
			ID:              c.Group.ID,
			Name:            c.Group.Name,
			Slug:            c.Group.Slug,
			ImageURL:        c.Group.ImageURL,
			MetaTitle:       c.Group.MetaTitle,
			MetaDescription: c.Group.MetaDescription,
			IsFeatured:      c.Group.IsFeatured,
			OrderIndex:      c.Group.OrderIndex,
		}
	}

	return CategoryRefView{
		ID: c.ID, Name: c.Name, GroupID: c.GroupID, Slug: c.Slug,
		ImageURL: c.ImageURL, MetaTitle: c.MetaTitle, MetaDescription: c.MetaDescription,
		IsFeatured: c.IsFeatured, OrderIndex: c.OrderIndex,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, DeletedAt: c.DeletedAt,
		Group: group,
	}
}

func NewProjectTypeView(pt *domain.ProjectTypeWithCategories, staff bool) ProjectTypeView {
	categories := make([]CategoryRefView, len(pt.Categories))
	for i, c := range pt.Categories {
		categories[i] = newCategoryRefView(c, staff)
	}

	return ProjectTypeView{
		ID:              pt.ID(),
		Name:            pt.Name(),
		Slug:            pt.Slug(),
		Image:           pt.Image(),
		MetaTitle:       pt.MetaTitle(),
		MetaDescription: pt.MetaDescription(),
		IsFeatured:      pt.IsFeatured(),
		OrderIndex:      pt.OrderIndex(),
		Content:         pt.Content(),
		Categories:      categories,
		CreatedAt:       pt.CreatedAt(),
		UpdatedAt:       pt.UpdatedAt(),
		DeletedAt:       pt.DeletedAt(),
	}
}

func NewProjectTypeViews(projectTypes []*domain.ProjectTypeWithCategories, staff bool) []ProjectTypeView {
	result := make([]ProjectTypeView, len(projectTypes))
	for i, pt := range projectTypes {
		result[i] = NewProjectTypeView(pt, staff)
	}
	return result
}

func newBareProjectTypeView(pt *domain.ProjectType) ProjectTypeView {
	return NewProjectTypeView(&domain.ProjectTypeWithCategories{ProjectType: pt}, true)
}

type CreateProjectTypeRequest struct {
	Name            string          `json:"name"`
	Slug            string          `json:"slug"`
	Image           *string         `json:"image"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      bool            `json:"is_featured"`
	OrderIndex      int             `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	CategoryIDs     []string        `json:"category_ids"`
}

type UpdateProjectTypeRequest struct {
	Name            *string         `json:"name"`
	Slug            *string         `json:"slug"`
	Image           *string         `json:"image"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsFeatured      *bool           `json:"is_featured"`
	OrderIndex      *int            `json:"order_index"`
	Content         json.RawMessage `json:"content"`
	CategoryIDs     *[]string       `json:"category_ids"`
}

func toCreateProjectTypeInput(req CreateProjectTypeRequest) domain.CreateProjectTypeInput {
	return domain.CreateProjectTypeInput{
		Name:            req.Name,
		Slug:            req.Slug,
		Image:           req.Image,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		CategoryIDs:     req.CategoryIDs,
	}
}

func toUpdateProjectTypeInput(id string, req UpdateProjectTypeRequest) domain.UpdateProjectTypeInput {
	return domain.UpdateProjectTypeInput{
		ID:              id,
		Name:            req.Name,
		Slug:            req.Slug,
		Image:           req.Image,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsFeatured:      req.IsFeatured,
		OrderIndex:      req.OrderIndex,
		Content:         req.Content,
		CategoryIDs:     req.CategoryIDs,
	}
}
