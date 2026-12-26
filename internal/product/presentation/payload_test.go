package presentation

import (
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
)

func TestNormalizeKeepsOnlyWhatGetsApplied(t *testing.T) {
	for raw, want := range map[string]string{
		`{"Slug":"lén","name":"Tên","extra":1}`: `{"name":"Tên"}`,
		`{"product_line_id":null}`:              `{"product_line_id":null}`,
	} {
		got, err := ProductChanges{}.Normalize(changes.ActionUpdate, []byte(raw))
		if err != nil || string(got) != want {
			t.Errorf("%s: got %s %v, want %s", raw, got, err, want)
		}
	}
	got, err := ProductChanges{}.Normalize(changes.ActionUpdate, []byte(`{"variants":[{"mpn":"A","original_price":1,"Original_Price":2,"extra":3}]}`))
	want := `{"variants":[{"mpn":"A","is_default":false,"is_component_only":false,"stock_status":"","original_price":2,"discount_percent":0,"is_active":false,"order_index":0}]}`
	if err != nil || string(got) != want {
		t.Errorf("nested: got %s %v", got, err)
	}
	if _, err := (ProductChanges{}).Normalize(changes.ActionCreate, []byte(`[]`)); err == nil {
		t.Error("a payload that is not an object must be refused")
	}
}

func TestProductLineNullClearsAbsentKeeps(t *testing.T) {
	cleared, err := decodeUpdatePayload("id", []byte(`{"product_line_id":null}`))
	if err != nil || cleared.ProductLineID == nil || *cleared.ProductLineID != "" {
		t.Errorf("null must clear, got %v %v", cleared.ProductLineID, err)
	}
	kept, err := decodeUpdatePayload("id", []byte(`{"name":"Tên mới"}`))
	if err != nil || kept.ProductLineID != nil {
		t.Errorf("absent must keep, got %v %v", kept.ProductLineID, err)
	}
}
