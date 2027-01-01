package application

import (
	"encoding/json"

	"github.com/u-huey/elc-go/internal/product/domain"
)

type ImageAssetDTO struct {
	URL          string            `json:"url"`
	Alt          string            `json:"alt,omitempty"`
	Caption      string            `json:"caption,omitempty"`
	CropVariants map[string]string `json:"cropVariants,omitempty"`
}

func NewImageAssetDTOs(images []domain.ImageAsset) []ImageAssetDTO {
	result := make([]ImageAssetDTO, len(images))
	for i, img := range images {
		result[i] = ImageAssetDTO{URL: img.URL, Alt: img.Alt, Caption: img.Caption, CropVariants: img.CropVariants}
	}
	return result
}

func toImageAssetDomainList(dtos []ImageAssetDTO) []domain.ImageAsset {
	if dtos == nil {
		return nil
	}
	result := make([]domain.ImageAsset, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ImageAsset{URL: d.URL, Alt: d.Alt, Caption: d.Caption, CropVariants: d.CropVariants}
	}
	return result
}

type VariantOptionSelectionDTO struct {
	OptionName string `json:"option_name"`
	Value      string `json:"value"`
}

func toVariantOptionSelectionDomainList(dtos []VariantOptionSelectionDTO) []domain.VariantOptionSelection {
	result := make([]domain.VariantOptionSelection, len(dtos))
	for i, d := range dtos {
		result[i] = domain.VariantOptionSelection{OptionName: d.OptionName, Value: d.Value}
	}
	return result
}

type VariantComponentRequest struct {
	ComponentIndex int     `json:"component_index"`
	Quantity       int     `json:"quantity"`
	Role           *string `json:"role,omitempty"`
}

func toVariantComponentDomainList(dtos []VariantComponentRequest) []domain.VariantComponentInput {
	result := make([]domain.VariantComponentInput, len(dtos))
	for i, d := range dtos {
		result[i] = domain.VariantComponentInput{ComponentIndex: d.ComponentIndex, Quantity: d.Quantity, Role: d.Role}
	}
	return result
}

type ProductOptionRequest struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

func toProductOptionInputList(dtos []ProductOptionRequest) []domain.ProductOptionInput {
	result := make([]domain.ProductOptionInput, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ProductOptionInput{Name: d.Name, Values: d.Values}
	}
	return result
}

type OptionalPrice struct {
	sent  bool
	value *int64
}

func (p *OptionalPrice) UnmarshalJSON(raw []byte) error {
	p.sent = true
	return json.Unmarshal(raw, &p.value)
}

func (p OptionalPrice) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.value)
}

type ProductVariantRequest struct {
	MPN              string                      `json:"mpn"`
	SKU              *string                     `json:"sku,omitempty"`
	GTIN             *string                     `json:"gtin,omitempty"`
	IsDefault        bool                        `json:"is_default"`
	IsComponentOnly  bool                        `json:"is_component_only"`
	StockStatus      string                      `json:"stock_status"`
	CostPrice        OptionalPrice               `json:"cost_price,omitzero"`
	OriginalPrice    int64                       `json:"original_price"`
	SalePrice        *int64                      `json:"sale_price,omitempty"`
	DiscountPercent  float64                     `json:"discount_percent"`
	Weight           *float64                    `json:"weight,omitempty"`
	IsActive         bool                        `json:"is_active"`
	OrderIndex       int                         `json:"order_index"`
	OptionSelections []VariantOptionSelectionDTO `json:"option_selections,omitempty"`
	Components       []VariantComponentRequest   `json:"components,omitempty"`
}

func toProductVariantInputList(dtos []ProductVariantRequest) []domain.ProductVariantInput {
	result := make([]domain.ProductVariantInput, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ProductVariantInput{
			MPN: d.MPN, SKU: d.SKU, GTIN: d.GTIN, IsDefault: d.IsDefault, IsComponentOnly: d.IsComponentOnly,
			StockStatus: d.StockStatus, CostPrice: d.CostPrice.value, KeepCostPrice: !d.CostPrice.sent,
			OriginalPrice: d.OriginalPrice, SalePrice: d.SalePrice, DiscountPercent: d.DiscountPercent,
			Weight: d.Weight, IsActive: d.IsActive, OrderIndex: d.OrderIndex,
			OptionSelections: toVariantOptionSelectionDomainList(d.OptionSelections),
			Components:       toVariantComponentDomainList(d.Components),
		}
	}
	return result
}

func toProductOptionInputListPtr(dtos *[]ProductOptionRequest) *[]domain.ProductOptionInput {
	if dtos == nil {
		return nil
	}
	result := toProductOptionInputList(*dtos)
	return &result
}

func toProductVariantInputListPtr(dtos *[]ProductVariantRequest) *[]domain.ProductVariantInput {
	if dtos == nil {
		return nil
	}
	result := toProductVariantInputList(*dtos)
	return &result
}

type AttributeValueRequest struct {
	AttributeDefinitionID string   `json:"attribute_definition_id"`
	ValueText             *string  `json:"value_text,omitempty"`
	ValueNumber           *float64 `json:"value_number,omitempty"`
	ValueBoolean          *bool    `json:"value_boolean,omitempty"`
	ValueOptions          []string `json:"value_options,omitempty"`
}

func toAttributeValueInputList(dtos []AttributeValueRequest) []domain.ProductAttributeValueInput {
	result := make([]domain.ProductAttributeValueInput, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ProductAttributeValueInput{
			AttributeDefinitionID: d.AttributeDefinitionID,
			ValueText:             d.ValueText, ValueNumber: d.ValueNumber, ValueBoolean: d.ValueBoolean,
			ValueOptions: d.ValueOptions,
		}
	}
	return result
}

func toAttributeValueInputListPtr(dtos *[]AttributeValueRequest) *[]domain.ProductAttributeValueInput {
	if dtos == nil {
		return nil
	}
	result := toAttributeValueInputList(*dtos)
	return &result
}

type CreateProductRequest struct {
	TopicLabels     []string                `json:"topic_labels"`
	CategoryID      string                  `json:"category_id"`
	BrandID         string                  `json:"brand_id"`
	Name            string                  `json:"name"`
	NameAlign       string                  `json:"name_align"`
	Slug            string                  `json:"slug"`
	Description     json.RawMessage         `json:"description"`
	Images          []ImageAssetDTO         `json:"images"`
	IsFeatured      bool                    `json:"is_featured"`
	OrderIndex      int                     `json:"order_index"`
	MetaTitle       *string                 `json:"meta_title"`
	MetaDescription *string                 `json:"meta_description"`
	ProductLineID   *string                 `json:"product_line_id,omitempty"`
	Highlights      []string                `json:"highlights,omitempty"`
	Options         []ProductOptionRequest  `json:"options,omitempty"`
	Variants        []ProductVariantRequest `json:"variants,omitempty"`
	AttributeValues []AttributeValueRequest `json:"attribute_values,omitempty"`
}

type UpdateProductRequest struct {
	TopicLabels     []string                 `json:"topic_labels"`
	CategoryID      *string                  `json:"category_id"`
	BrandID         *string                  `json:"brand_id"`
	Name            *string                  `json:"name"`
	NameAlign       *string                  `json:"name_align"`
	Slug            *string                  `json:"slug"`
	Description     json.RawMessage          `json:"description"`
	Images          []ImageAssetDTO          `json:"images"`
	IsFeatured      *bool                    `json:"is_featured"`
	OrderIndex      *int                     `json:"order_index"`
	MetaTitle       *string                  `json:"meta_title"`
	MetaDescription *string                  `json:"meta_description"`
	ProductLineID   *string                  `json:"product_line_id"`
	Highlights      []string                 `json:"highlights"`
	Options         *[]ProductOptionRequest  `json:"options"`
	Variants        *[]ProductVariantRequest `json:"variants"`
	AttributeValues *[]AttributeValueRequest `json:"attribute_values"`
}
