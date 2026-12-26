package presentation

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"github.com/u-huey/elc-go/internal/product/domain"
)

var (
	createRequestFields = jsonFields(reflect.TypeOf(createProductRequest{}))
	updateRequestFields = jsonFields(reflect.TypeOf(updateProductRequest{}))
)

func jsonFields(t reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			fields[name] = t.Field(i).Type
		}
	}
	return fields
}

func canonicalPayload(raw []byte, known map[string]reflect.Type) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return nil, errors.New("body must be a JSON object")
	}
	for name, value := range fields {
		fieldType, ok := known[name]
		if !ok {
			delete(fields, name)
			continue
		}
		typed := reflect.New(fieldType)
		if err := json.Unmarshal(value, typed.Interface()); err != nil {
			return nil, err
		}
		canonical, err := json.Marshal(typed.Elem().Interface())
		if err != nil {
			return nil, err
		}
		fields[name] = canonical
	}
	return json.Marshal(fields)
}

func toCreateInput(req createProductRequest) domain.CreateProductInput {
	return domain.CreateProductInput{
		CategoryID: req.CategoryID, BrandID: req.BrandID,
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
		ID:         id,
		CategoryID: req.CategoryID, BrandID: req.BrandID,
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
