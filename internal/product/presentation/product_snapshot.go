package presentation

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/u-huey/elc-go/internal/product/domain"
)

type productSnapshot struct {
	CategoryID      string                     `json:"category_id"`
	BrandID         string                     `json:"brand_id"`
	Name            string                     `json:"name"`
	NameAlign       string                     `json:"name_align"`
	Slug            string                     `json:"slug"`
	Description     json.RawMessage            `json:"description"`
	Images          []imageAssetDTO            `json:"images"`
	IsFeatured      bool                       `json:"is_featured"`
	OrderIndex      int                        `json:"order_index"`
	MetaTitle       *string                    `json:"meta_title"`
	MetaDescription *string                    `json:"meta_description"`
	ProductLineID   *string                    `json:"product_line_id"`
	Highlights      []string                   `json:"highlights"`
	TopicLabels     []string                   `json:"topic_labels,omitempty"`
	Options         []productOptionRequestDTO  `json:"options"`
	Variants        []variantSnapshot          `json:"variants"`
	AttributeValues []attributeValueRequestDTO `json:"attribute_values"`
	Status          string                     `json:"status"`
	UpdatedAt       time.Time                  `json:"updated_at"`
	DeletedAt       *time.Time                 `json:"deleted_at"`
}

type variantSnapshot struct {
	MPN              string                       `json:"mpn"`
	SKU              string                       `json:"sku"`
	GTIN             *string                      `json:"gtin"`
	IsDefault        bool                         `json:"is_default"`
	IsComponentOnly  bool                         `json:"is_component_only"`
	StockStatus      string                       `json:"stock_status"`
	OriginalPrice    int64                        `json:"original_price"`
	SalePrice        *int64                       `json:"sale_price"`
	DiscountPercent  float64                      `json:"discount_percent"`
	Weight           *float64                     `json:"weight"`
	IsActive         bool                         `json:"is_active"`
	OrderIndex       int                          `json:"order_index"`
	OptionSelections []variantOptionSelectionDTO  `json:"option_selections"`
	Components       []variantComponentRequestDTO `json:"components"`
}

func toProductSnapshot(p *domain.ProductWithRelations) productSnapshot {
	s := productSnapshot{
		CategoryID: p.CategoryID(), BrandID: p.BrandID(), Name: p.Name(), NameAlign: p.NameAlign(), Slug: p.Slug(),
		Description: p.Description(), Images: toImageAssetDTOList(p.Images()), IsFeatured: p.IsFeatured(),
		OrderIndex: p.OrderIndex(), MetaTitle: p.MetaTitle(), MetaDescription: p.MetaDescription(),
		ProductLineID: p.ProductLineID(), Highlights: p.Highlights(), TopicLabels: p.TopicLabels(),
		Options: []productOptionRequestDTO{}, Variants: []variantSnapshot{}, AttributeValues: []attributeValueRequestDTO{},
		Status: string(p.Status()), UpdatedAt: p.UpdatedAt(), DeletedAt: p.DeletedAt(),
	}

	selections := map[string]variantOptionSelectionDTO{}
	for _, option := range p.Options {
		values := []string{}
		for _, v := range option.Values {
			values = append(values, v.Value)
			selections[v.ID] = variantOptionSelectionDTO{OptionName: option.Name, Value: v.Value}
		}
		s.Options = append(s.Options, productOptionRequestDTO{Name: option.Name, Values: values})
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
			OptionSelections: []variantOptionSelectionDTO{}, Components: []variantComponentRequestDTO{},
		}
		for _, id := range v.OptionValueIDs() {
			out.OptionSelections = append(out.OptionSelections, selections[id])
		}
		slices.SortFunc(out.OptionSelections, func(a, b variantOptionSelectionDTO) int {
			return strings.Compare(a.OptionName+"\x00"+a.Value, b.OptionName+"\x00"+b.Value)
		})
		for _, c := range v.Components() {
			if i, ok := index[c.Component.ID]; ok {
				out.Components = append(out.Components, variantComponentRequestDTO{ComponentIndex: i, Quantity: c.Quantity, Role: c.Role})
			}
		}
		slices.SortStableFunc(out.Components, func(a, b variantComponentRequestDTO) int { return a.ComponentIndex - b.ComponentIndex })
		s.Variants = append(s.Variants, out)
	}

	for _, v := range p.AttributeValues {
		s.AttributeValues = append(s.AttributeValues, attributeValueRequestDTO{
			AttributeDefinitionID: v.AttributeDefinitionID, ValueText: v.ValueText, ValueNumber: v.ValueNumber,
			ValueBoolean: v.ValueBoolean, ValueOptions: v.ValueOptions,
		})
	}
	return s
}
