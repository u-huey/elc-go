package presentation

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
)

type categoryRefResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`
}

type brandRefResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Slug            string  `json:"slug"`
	LogoURL         string  `json:"logo_url"`
	MetaTitle       *string `json:"meta_title"`
	MetaDescription *string `json:"meta_description"`
	IsFeatured      bool    `json:"is_featured"`
	OrderIndex      int     `json:"order_index"`
}

type productResponse struct {
	TopicLabels        []string                    `json:"topic_labels,omitempty"`
	ID                 string                      `json:"id"`
	CategoryID         string                      `json:"category_id"`
	BrandID            string                      `json:"brand_id"`
	Name               string                      `json:"name"`
	NameAlign          string                      `json:"name_align"`
	Slug               string                      `json:"slug"`
	Description        json.RawMessage             `json:"description"`
	Images             []application.ImageAssetDTO `json:"images"`
	IsFeatured         bool                        `json:"is_featured"`
	Status             string                      `json:"status"`
	OrderIndex         int                         `json:"order_index"`
	MetaTitle          *string                     `json:"meta_title"`
	MetaDescription    *string                     `json:"meta_description"`
	ProductLineID      *string                     `json:"product_line_id"`
	Highlights         []string                    `json:"highlights"`
	DefaultVariantID   *string                     `json:"default_variant_id"`
	DisplayPrice       *int64                      `json:"display_price"`
	DisplayStockStatus *string                     `json:"display_stock_status"`
	PriceMin           *int64                      `json:"price_min"`
	PriceMax           *int64                      `json:"price_max"`
	CreatedAt          time.Time                   `json:"created_at"`
	UpdatedAt          time.Time                   `json:"updated_at"`
	DeletedAt          *time.Time                  `json:"deleted_at"`
	Category           *categoryRefResponse        `json:"category"`
	Brand              *brandRefResponse           `json:"brand"`
	Options            []productOptionResponse     `json:"options,omitempty"`
	Variants           []productVariantResponse    `json:"variants,omitempty"`
	AttributeValues    []attributeValueResponse    `json:"attribute_values,omitempty"`
	CapacitySiblings   []capacitySiblingResponse   `json:"capacity_siblings,omitempty"`
}

func toProductResponse(p *domain.ProductWithRelations, staff bool) productResponse {
	resp := toPlainProductResponse(p.Product)
	if p.Category != nil && (staff || !p.Category.Deleted) {
		resp.Category = &categoryRefResponse{
			ID: p.Category.ID, Name: p.Category.Name, Slug: p.Category.Slug,
			MetaTitle: p.Category.MetaTitle, MetaDescription: p.Category.MetaDescription,
		}
	}
	if p.Brand != nil && (staff || !p.Brand.Deleted) {
		resp.Brand = &brandRefResponse{
			ID: p.Brand.ID, Name: p.Brand.Name, Slug: p.Brand.Slug, LogoURL: p.Brand.LogoURL,
			MetaTitle: p.Brand.MetaTitle, MetaDescription: p.Brand.MetaDescription,
			IsFeatured: p.Brand.IsFeatured, OrderIndex: p.Brand.OrderIndex,
		}
	}
	if p.Options != nil {
		resp.Options = toProductOptionResponseList(p.Options)
	}
	if p.Variants != nil {
		resp.Variants = toProductVariantResponseList(p.Variants)
	}
	if p.AttributeValues != nil {
		resp.AttributeValues = toAttributeValueResponseList(p.AttributeValues)
	}
	if p.CapacitySiblings != nil {
		resp.CapacitySiblings = toCapacitySiblingResponseList(p.CapacitySiblings)
	}
	return resp
}

// toPlainProductResponse is used for Create/Update, which only ever return a
// plain *domain.Product (no joined relations) — same split as service's
// toPlainServiceResponse.
func toPlainProductResponse(p *domain.Product) productResponse {
	return productResponse{
		ID:                 p.ID(),
		TopicLabels:        p.TopicLabels(),
		CategoryID:         p.CategoryID(),
		BrandID:            p.BrandID(),
		Name:               p.Name(),
		NameAlign:          p.NameAlign(),
		Slug:               p.Slug(),
		Description:        p.Description(),
		Images:             application.NewImageAssetDTOs(p.Images()),
		IsFeatured:         p.IsFeatured(),
		Status:             string(p.Status()),
		OrderIndex:         p.OrderIndex(),
		MetaTitle:          p.MetaTitle(),
		MetaDescription:    p.MetaDescription(),
		ProductLineID:      p.ProductLineID(),
		Highlights:         p.Highlights(),
		DefaultVariantID:   p.DefaultVariantID(),
		DisplayPrice:       p.DisplayPrice(),
		DisplayStockStatus: p.DisplayStockStatus(),
		PriceMin:           p.PriceMin(),
		PriceMax:           p.PriceMax(),
		CreatedAt:          p.CreatedAt(),
		UpdatedAt:          p.UpdatedAt(),
		DeletedAt:          p.DeletedAt(),
	}
}

func toProductResponseList(products []*domain.ProductWithRelations, staff bool) []productResponse {
	result := make([]productResponse, len(products))
	for i, p := range products {
		result[i] = toProductResponse(p, staff)
	}
	return result
}

type productListResponse struct {
	Data       []productResponse     `json:"data"`
	TotalCount int                   `json:"total_count"`
	Facets     productFacetsResponse `json:"facets"`
}

func toProductListResponse(result *domain.ProductListResult, staff bool) productListResponse {
	return productListResponse{
		Data:       toProductResponseList(result.Products, staff),
		TotalCount: result.TotalCount,
		Facets:     toProductFacetsResponse(result.Facets, staff),
	}
}

type categoryPreviewResponse struct {
	CategoryID string            `json:"category_id"`
	TotalCount int               `json:"total_count"`
	Products   []productResponse `json:"products"`
}

type categoryPreviewListResponse struct {
	Data []categoryPreviewResponse `json:"data"`
}

func toCategoryPreviewListResponse(previews []domain.CategoryPreview) categoryPreviewListResponse {
	data := make([]categoryPreviewResponse, len(previews))
	for i, p := range previews {
		data[i] = categoryPreviewResponse{
			CategoryID: p.CategoryID, TotalCount: p.TotalCount,
			Products: toProductResponseList(p.Products, false),
		}
	}
	return categoryPreviewListResponse{Data: data}
}

type brandFacetResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	LogoURL string `json:"logo_url"`
	Count   int    `json:"count"`
}

type categoryFacetResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int    `json:"count"`
}

type numberBucketResponse struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int     `json:"count"`
}

func toNumberBucketResponseList(buckets []domain.NumberBucket) []numberBucketResponse {
	result := make([]numberBucketResponse, len(buckets))
	for i, b := range buckets {
		result[i] = numberBucketResponse{Min: b.Min, Max: b.Max, Count: b.Count}
	}
	return result
}

type priceFacetResponse struct {
	Min     int64                  `json:"min"`
	Max     int64                  `json:"max"`
	Buckets []numberBucketResponse `json:"buckets"`
}

type attributeFacetOptionResponse struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type attributeFacetResponse struct {
	Code       string                         `json:"code"`
	Name       string                         `json:"name"`
	GroupLabel *string                        `json:"group_label"`
	DataType   string                         `json:"data_type"`
	Unit       *string                        `json:"unit"`
	Options    []attributeFacetOptionResponse `json:"options,omitempty"`
	Min        *float64                       `json:"min,omitempty"`
	Max        *float64                       `json:"max,omitempty"`
	Buckets    []numberBucketResponse         `json:"buckets,omitempty"`
}

type productFacetsResponse struct {
	Brands     []brandFacetResponse     `json:"brands"`
	Categories []categoryFacetResponse  `json:"categories"`
	Price      priceFacetResponse       `json:"price"`
	Attributes []attributeFacetResponse `json:"attributes"`
}

func toProductFacetsResponse(facets domain.ProductFacets, staff bool) productFacetsResponse {
	brands := make([]brandFacetResponse, 0, len(facets.Brands))
	for _, b := range facets.Brands {
		if staff || !b.Deleted {
			brands = append(brands, brandFacetResponse{ID: b.ID, Name: b.Name, Slug: b.Slug, LogoURL: b.LogoURL, Count: b.Count})
		}
	}

	categories := make([]categoryFacetResponse, 0, len(facets.Categories))
	for _, c := range facets.Categories {
		if staff || !c.Deleted {
			categories = append(categories, categoryFacetResponse{ID: c.ID, Name: c.Name, Slug: c.Slug, Count: c.Count})
		}
	}

	attributes := make([]attributeFacetResponse, len(facets.Attributes))
	for i, a := range facets.Attributes {
		options := make([]attributeFacetOptionResponse, len(a.Options))
		for j, o := range a.Options {
			options[j] = attributeFacetOptionResponse{Value: o.Value, Count: o.Count}
		}
		attributes[i] = attributeFacetResponse{
			Code: a.Code, Name: a.Name, GroupLabel: a.GroupLabel, DataType: a.DataType, Unit: a.Unit,
			Options: options, Min: a.Min, Max: a.Max, Buckets: toNumberBucketResponseList(a.Buckets),
		}
	}

	return productFacetsResponse{
		Brands:     brands,
		Categories: categories,
		Price: priceFacetResponse{
			Min: facets.Price.Min, Max: facets.Price.Max,
			Buckets: toNumberBucketResponseList(facets.Price.Buckets),
		},
		Attributes: attributes,
	}
}

type productOptionValueResponse struct {
	ID         string `json:"id"`
	Value      string `json:"value"`
	OrderIndex int    `json:"order_index"`
}

type productOptionResponse struct {
	ID         string                       `json:"id"`
	Name       string                       `json:"name"`
	OrderIndex int                          `json:"order_index"`
	Values     []productOptionValueResponse `json:"values"`
}

func toProductOptionResponseList(options []domain.ProductOption) []productOptionResponse {
	result := make([]productOptionResponse, len(options))
	for i, o := range options {
		values := make([]productOptionValueResponse, len(o.Values))
		for j, v := range o.Values {
			values[j] = productOptionValueResponse{ID: v.ID, Value: v.Value, OrderIndex: v.OrderIndex}
		}
		result[i] = productOptionResponse{ID: o.ID, Name: o.Name, OrderIndex: o.OrderIndex, Values: values}
	}
	return result
}

type variantComponentResponse struct {
	ID           string  `json:"id"`
	ComponentID  string  `json:"component_id"`
	ComponentMPN string  `json:"component_mpn"`
	ComponentSKU string  `json:"component_sku"`
	Quantity     int     `json:"quantity"`
	Role         *string `json:"role,omitempty"`
}

// productVariantResponse deliberately omits cost_price — internal margin
// data, never exposed through the API even though it's stored, per
// docs/product-v2-design.md.
type productVariantResponse struct {
	ID              string                     `json:"id"`
	MPN             string                     `json:"mpn"`
	SKU             string                     `json:"sku"`
	GTIN            *string                    `json:"gtin"`
	IsDefault       bool                       `json:"is_default"`
	IsStandalone    bool                       `json:"is_standalone"`
	StockStatus     string                     `json:"stock_status"`
	OriginalPrice   int64                      `json:"original_price"`
	SalePrice       *int64                     `json:"sale_price"`
	DiscountPercent float64                    `json:"discount_percent"`
	DisplayPrice    int64                      `json:"display_price"`
	Weight          *float64                   `json:"weight"`
	IsActive        bool                       `json:"is_active"`
	OrderIndex      int                        `json:"order_index"`
	OptionValueIDs  []string                   `json:"option_value_ids"`
	Components      []variantComponentResponse `json:"components,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

func toProductVariantResponseList(variants []*domain.ProductVariant) []productVariantResponse {
	result := make([]productVariantResponse, len(variants))
	for i, v := range variants {
		components := make([]variantComponentResponse, len(v.Components()))
		for j, c := range v.Components() {
			components[j] = variantComponentResponse{
				ID: c.ID, ComponentID: c.Component.ID, ComponentMPN: c.Component.MPN, ComponentSKU: c.Component.SKU,
				Quantity: c.Quantity, Role: c.Role,
			}
		}
		result[i] = productVariantResponse{
			ID: v.ID(), MPN: v.MPN(), SKU: v.SKU(), GTIN: v.GTIN(),
			IsDefault: v.IsDefault(), IsStandalone: v.IsStandalone(), StockStatus: v.StockStatus(),
			OriginalPrice: v.OriginalPrice(), SalePrice: v.SalePrice(), DiscountPercent: v.DiscountPercent(),
			DisplayPrice: v.DisplayPrice(), Weight: v.Weight(), IsActive: v.IsActive(), OrderIndex: v.OrderIndex(),
			OptionValueIDs: v.OptionValueIDs(), Components: components,
			CreatedAt: v.CreatedAt(), UpdatedAt: v.UpdatedAt(),
		}
	}
	return result
}

type attributeValueResponse struct {
	ID                    string   `json:"id"`
	AttributeDefinitionID string   `json:"attribute_definition_id"`
	Code                  string   `json:"code"`
	Name                  string   `json:"name"`
	GroupLabel            *string  `json:"group_label"`
	DataType              string   `json:"data_type"`
	Unit                  *string  `json:"unit"`
	Options               []string `json:"options"`
	ValueText             *string  `json:"value_text"`
	ValueNumber           *float64 `json:"value_number"`
	ValueBoolean          *bool    `json:"value_boolean"`
	ValueOptions          []string `json:"value_options"`
}

func toAttributeValueResponseList(refs []domain.AttributeValueRef) []attributeValueResponse {
	result := make([]attributeValueResponse, len(refs))
	for i, ref := range refs {
		result[i] = attributeValueResponse{
			ID: ref.ID, AttributeDefinitionID: ref.AttributeDefinitionID, Code: ref.Code, Name: ref.Name,
			GroupLabel: ref.GroupLabel, DataType: ref.DataType, Unit: ref.Unit, Options: ref.Options,
			ValueText: ref.ValueText, ValueNumber: ref.ValueNumber, ValueBoolean: ref.ValueBoolean,
			ValueOptions: ref.ValueOptions,
		}
	}
	return result
}

type capacitySiblingResponse struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	CapacityLabel string `json:"capacity_label"`
	IsCurrent     bool   `json:"is_current"`
}

func toCapacitySiblingResponseList(siblings []domain.CapacitySibling) []capacitySiblingResponse {
	result := make([]capacitySiblingResponse, len(siblings))
	for i, s := range siblings {
		result[i] = capacitySiblingResponse{
			ID: s.ID, Slug: s.Slug, Name: s.Name, CapacityLabel: s.CapacityLabel, IsCurrent: s.IsCurrent,
		}
	}
	return result
}

type byIDsRequest struct {
	IDs []string `json:"ids"`
}
