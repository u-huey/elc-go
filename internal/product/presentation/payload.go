package presentation

import (
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/product/domain"
)

var (
	createRequestFields = changes.JSONFields(reflect.TypeOf(createProductRequest{}))
	updateRequestFields = changes.JSONFields(reflect.TypeOf(updateProductRequest{}))
)

func toCreateInput(req createProductRequest) domain.CreateProductInput {
	return domain.CreateProductInput{
		TopicLabels: req.TopicLabels,
		CategoryID:  req.CategoryID, BrandID: req.BrandID,
		Name: req.Name, NameAlign: req.NameAlign, Slug: req.Slug,
		Description: req.Description,
		Images:      toImageAssetDomainList(req.Images),
		IsFeatured:  req.IsFeatured, OrderIndex: req.OrderIndex,
		MetaTitle: req.MetaTitle, MetaDescription: req.MetaDescription,
		ProductLineID:   req.ProductLineID,
		Highlights:      req.Highlights,
		Options:         toProductOptionInputList(req.Options),
		Variants:        toProductVariantInputList(req.Variants),
		AttributeValues: toAttributeValueInputList(req.AttributeValues),
	}
}

func decodeCreatePayload(payload json.RawMessage) (domain.CreateProductInput, error) {
	var req createProductRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return domain.CreateProductInput{}, err
	}
	return toCreateInput(req), nil
}

func decodeUpdatePayload(id string, payload json.RawMessage) (domain.UpdateProductInput, error) {
	var req updateProductRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return domain.UpdateProductInput{}, err
	}
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(payload, &sent); err != nil {
		return domain.UpdateProductInput{}, err
	}
	if string(sent["product_line_id"]) == "null" {
		req.ProductLineID = new(string)
	}
	return domain.UpdateProductInput{
		ID:          id,
		TopicLabels: req.TopicLabels,
		CategoryID:  req.CategoryID, BrandID: req.BrandID,
		Name: req.Name, NameAlign: req.NameAlign, Slug: req.Slug,
		Description: req.Description,
		Images:      toImageAssetDomainList(req.Images),
		IsFeatured:  req.IsFeatured, OrderIndex: req.OrderIndex,
		MetaTitle: req.MetaTitle, MetaDescription: req.MetaDescription,
		ProductLineID:   req.ProductLineID,
		Highlights:      req.Highlights,
		Options:         toProductOptionInputListPtr(req.Options),
		Variants:        toProductVariantInputListPtr(req.Variants),
		AttributeValues: toAttributeValueInputListPtr(req.AttributeValues),
	}, nil
}
