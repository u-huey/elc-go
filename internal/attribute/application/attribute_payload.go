package application

import (
	"time"

	"github.com/u-huey/elc-go/internal/attribute/domain"
)

type AttributeDefinitionView struct {
	ID          string     `json:"id"`
	CategoryIDs []string   `json:"category_ids"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	GroupLabel  *string    `json:"group_label"`
	DataType    string     `json:"data_type"`
	Unit        *string    `json:"unit"`
	Options     []string   `json:"options"`
	OrderIndex  int        `json:"order_index"`
	IsRequired  bool       `json:"is_required"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func NewAttributeDefinitionView(d *domain.AttributeDefinitionWithCategories) AttributeDefinitionView {
	return AttributeDefinitionView{
		ID:          d.ID(),
		CategoryIDs: orEmptyStrings(d.CategoryIDs),
		Code:        d.Code(),
		Name:        d.Name(),
		GroupLabel:  d.GroupLabel(),
		DataType:    d.DataType(),
		Unit:        d.Unit(),
		Options:     d.Options(),
		OrderIndex:  d.OrderIndex(),
		IsRequired:  d.IsRequired(),
		CreatedAt:   d.CreatedAt(),
		UpdatedAt:   d.UpdatedAt(),
		DeletedAt:   d.DeletedAt(),
	}
}

func NewAttributeDefinitionViews(defs []*domain.AttributeDefinitionWithCategories) []AttributeDefinitionView {
	result := make([]AttributeDefinitionView, len(defs))
	for i, d := range defs {
		result[i] = NewAttributeDefinitionView(d)
	}
	return result
}

func orEmptyStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

type CreateAttributeDefinitionRequest struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	GroupLabel  *string  `json:"group_label"`
	DataType    string   `json:"data_type"`
	Unit        *string  `json:"unit"`
	Options     []string `json:"options"`
	OrderIndex  int      `json:"order_index"`
	IsRequired  bool     `json:"is_required"`
	CategoryIDs []string `json:"category_ids"`
}

type UpdateAttributeDefinitionRequest struct {
	Name        *string   `json:"name"`
	GroupLabel  *string   `json:"group_label"`
	Unit        *string   `json:"unit"`
	Options     *[]string `json:"options"`
	OrderIndex  *int      `json:"order_index"`
	IsRequired  *bool     `json:"is_required"`
	CategoryIDs *[]string `json:"category_ids"`
}

type AttachCategoriesRequest struct {
	CategoryIDs []string `json:"category_ids"`
}

func toCreateInput(req CreateAttributeDefinitionRequest) domain.CreateAttributeDefinitionInput {
	return domain.CreateAttributeDefinitionInput{
		Code: req.Code, Name: req.Name, GroupLabel: req.GroupLabel,
		DataType: req.DataType, Unit: req.Unit, Options: req.Options, OrderIndex: req.OrderIndex, IsRequired: req.IsRequired,
	}
}

func toUpdateInput(id string, req UpdateAttributeDefinitionRequest) domain.UpdateAttributeDefinitionInput {
	return domain.UpdateAttributeDefinitionInput{
		ID: id, Name: req.Name, GroupLabel: req.GroupLabel, Unit: req.Unit,
		Options: req.Options, OrderIndex: req.OrderIndex, IsRequired: req.IsRequired,
	}
}
