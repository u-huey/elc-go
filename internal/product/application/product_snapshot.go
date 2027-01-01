package application

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/u-huey/elc-go/internal/product/domain"
)

type productSnapshot struct {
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
	ProductLineID   *string                 `json:"product_line_id"`
	Highlights      []string                `json:"highlights"`
	TopicLabels     []string                `json:"topic_labels,omitempty"`
	Options         []ProductOptionRequest  `json:"options"`
	Variants        []variantSnapshot       `json:"variants"`
	AttributeValues []AttributeValueRequest `json:"attribute_values"`
	Status          string                  `json:"status"`
	UpdatedAt       time.Time               `json:"updated_at"`
	DeletedAt       *time.Time              `json:"deleted_at"`
}

type variantSnapshot struct {
	MPN              string                      `json:"mpn"`
	SKU              string                      `json:"sku"`
	GTIN             *string                     `json:"gtin"`
	IsDefault        bool                        `json:"is_default"`
	IsComponentOnly  bool                        `json:"is_component_only"`
	StockStatus      string                      `json:"stock_status"`
	OriginalPrice    int64                       `json:"original_price"`
	SalePrice        *int64                      `json:"sale_price"`
	DiscountPercent  float64                     `json:"discount_percent"`
	Weight           *float64                    `json:"weight"`
	IsActive         bool                        `json:"is_active"`
	OrderIndex       int                         `json:"order_index"`
	OptionSelections []VariantOptionSelectionDTO `json:"option_selections"`
	Components       []VariantComponentRequest   `json:"components"`
}

func toProductSnapshot(p *domain.ProductWithRelations) productSnapshot {
	s := productSnapshot{
		CategoryID: p.CategoryID(), BrandID: p.BrandID(), Name: p.Name(), NameAlign: p.NameAlign(), Slug: p.Slug(),
		Description: p.Description(), Images: NewImageAssetDTOs(p.Images()), IsFeatured: p.IsFeatured(),
		OrderIndex: p.OrderIndex(), MetaTitle: p.MetaTitle(), MetaDescription: p.MetaDescription(),
		ProductLineID: p.ProductLineID(), Highlights: p.Highlights(), TopicLabels: p.TopicLabels(),
		Options: []ProductOptionRequest{}, Variants: []variantSnapshot{}, AttributeValues: []AttributeValueRequest{},
		Status: string(p.Status()), UpdatedAt: p.UpdatedAt(), DeletedAt: p.DeletedAt(),
	}

	selections := map[string]VariantOptionSelectionDTO{}
	for _, option := range p.Options {
		values := []string{}
		for _, v := range option.Values {
			values = append(values, v.Value)
			selections[v.ID] = VariantOptionSelectionDTO{OptionName: option.Name, Value: v.Value}
		}
		s.Options = append(s.Options, ProductOptionRequest{Name: option.Name, Values: values})
	}

	index := map[string]int{}
	for i, v := range p.Variants {
		index[v.ID()] = i
	}
	for _, v := range p.Variants {
		out := variantSnapshot{
			MPN: v.MPN(), SKU: v.SKU(), GTIN: v.GTIN(), IsDefault: v.IsDefault(), IsComponentOnly: !v.IsStandalone(),
			StockStatus: v.StockStatus(), OriginalPrice: v.OriginalPrice(), SalePrice: v.SalePrice(),
			DiscountPercent: v.DiscountPercent(), Weight: v.Weight(), IsActive: v.IsActive(), OrderIndex: v.OrderIndex(),
			OptionSelections: []VariantOptionSelectionDTO{}, Components: []VariantComponentRequest{},
		}
		for _, id := range v.OptionValueIDs() {
			out.OptionSelections = append(out.OptionSelections, selections[id])
		}
		slices.SortFunc(out.OptionSelections, func(a, b VariantOptionSelectionDTO) int {
			return strings.Compare(a.OptionName+"\x00"+a.Value, b.OptionName+"\x00"+b.Value)
		})
		for _, c := range v.Components() {
			if i, ok := index[c.Component.ID]; ok {
				out.Components = append(out.Components, VariantComponentRequest{ComponentIndex: i, Quantity: c.Quantity, Role: c.Role})
			}
		}
		slices.SortStableFunc(out.Components, func(a, b VariantComponentRequest) int { return a.ComponentIndex - b.ComponentIndex })
		s.Variants = append(s.Variants, out)
	}

	for _, v := range p.AttributeValues {
		s.AttributeValues = append(s.AttributeValues, AttributeValueRequest{
			AttributeDefinitionID: v.AttributeDefinitionID, ValueText: v.ValueText, ValueNumber: v.ValueNumber,
			ValueBoolean: v.ValueBoolean, ValueOptions: v.ValueOptions,
		})
	}
	return s
}
