package domain

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const (
	optionsField  = "options"
	variantsField = "variants"
)

var (
	VariantKeys = map[string]string{
		"mpn": "text", "remove": "boolean", "sku": "text", "gtin": "text", "is_default": "boolean", "is_component_only": "boolean",
		"stock_status": "text", "original_price": "money", "sale_price": "money or blank", "discount_percent": "number",
		"weight": "number or blank", "is_active": "boolean", "option_selections": "option_selection[]", "components": "component[]",
	}
	clearableVariantKeys = []string{"gtin", "sale_price", "weight"}
)

func CheckVariantRemoval(role string, fields map[string]any) error {
	variants, _ := fields[variantsField].([]any)
	removes := slices.ContainsFunc(variants, func(item any) bool {
		variant, _ := item.(map[string]any)
		return variant["remove"] == true
	})
	if removes && !authdomain.CanDeleteContent(role) {
		return apperr.NewForbiddenError("vai của bạn không được đề xuất bỏ biến thể, vì giá vốn đã lưu của nó mất hẳn")
	}
	return nil
}

func completeVariants(sent []any, current, original []map[string]any) ([]map[string]any, error) {
	variants, err := componentsByMPN(current)
	if err != nil {
		return nil, err
	}
	originals, err := componentsByMPN(original)
	if err != nil {
		return nil, err
	}
	seen, newDefault := map[string]bool{}, ""
	for i, item := range sent {
		path := fmt.Sprintf("%s[%d]", variantsField, i)
		object, _ := item.(map[string]any)
		changes := maps.Clone(object)
		mpn, _ := changes["mpn"].(string)
		at := indexOfMPN(variants, mpn)
		switch {
		case mpn == "" || mpn != strings.TrimSpace(mpn):
			return nil, invalid(path + ".mpn: thiếu hoặc thừa khoảng trắng")
		case seen[mpn]:
			return nil, invalid(path + ".mpn: trùng " + mpn + " trong một lần gửi")
		}
		seen[mpn] = true
		if changes["remove"] == true {
			if at < 0 || len(changes) != 2 {
				return nil, invalid(path + ": remove chỉ gửi kèm mpn của biến thể đang có")
			}
			variants = slices.Delete(variants, at, at+1)
			continue
		}
		delete(changes, "remove")
		if err := tidyVariant(path, changes); err != nil {
			return nil, err
		}
		if changes["is_default"] == true {
			if newDefault != "" {
				return nil, invalid(path + ".is_default: chỉ một biến thể được là mặc định")
			}
			newDefault = mpn
		}
		if at < 0 {
			if from := indexOfMPN(originals, mpn); from >= 0 {
				at = min(from, len(variants))
				variants = slices.Insert(variants, at, restoredVariant(originals[from], variants))
			} else if hasMPNInAnyCase(mpn, current, original, variants) {
				return nil, invalid(path + ".mpn: " + mpn + " chỉ khác chữ hoa, chữ thường với mã đã có")
			} else if changes["original_price"] == nil || changes["is_active"] == nil {
				return nil, invalid(path + ": biến thể mới " + mpn + " cần original_price và is_active")
			} else {
				at = len(variants)
				variants = append(variants, map[string]any{"order_index": at})
			}
		}
		maps.Copy(variants[at], changes)
		for _, key := range clearableVariantKeys {
			if variants[at][key] == "" {
				delete(variants[at], key)
			}
		}
	}
	if newDefault != "" {
		for _, variant := range variants {
			variant["is_default"] = variant["mpn"] == newDefault
		}
	}
	if hasDefault(current) && !hasDefault(variants) {
		return nil, invalid("variants: cần chỉ định biến thể mặc định mới bằng is_default: true")
	}
	return variants, componentsByIndex(variants)
}

func restoredVariant(original map[string]any, variants []map[string]any) map[string]any {
	restored := maps.Clone(original)
	if hasDefault(variants) {
		restored["is_default"] = false
	}
	return restored
}

func hasMPNInAnyCase(mpn string, lists ...[]map[string]any) bool {
	return slices.ContainsFunc(slices.Concat(lists...), func(variant map[string]any) bool {
		other, _ := variant["mpn"].(string)
		return strings.EqualFold(other, mpn)
	})
}

func tidyVariant(path string, changes map[string]any) error {
	if discount, given := changes["discount_percent"].(float64); given && (discount < 0 || discount > 100) {
		return invalid(path + ".discount_percent: phải từ 0 đến 100")
	}
	if weight, given := changes["weight"].(float64); given && weight < 0 {
		return invalid(path + ".weight: không được âm")
	}
	if sku, given := changes["sku"]; given && sku == "" {
		return invalid(path + ".sku: không bỏ trống được; biến thể mới không gửi sku thì server tự đặt")
	}
	if selections, given := changes["option_selections"].([]any); given {
		name := func(item any) string {
			selection, _ := item.(map[string]any)
			return fmt.Sprint(selection["option_name"], "\x00", selection["value"])
		}
		changes["option_selections"] = slices.SortedFunc(slices.Values(selections), func(a, b any) int { return strings.Compare(name(a), name(b)) })
	}
	return nil
}

func componentsByMPN(current []map[string]any) ([]map[string]any, error) {
	variants := make([]map[string]any, len(current))
	for i, variant := range current {
		variants[i] = maps.Clone(variant)
		components, _ := variant["components"].([]any)
		named := make([]any, len(components))
		for j, item := range components {
			component, _ := item.(map[string]any)
			index, _ := component["component_index"].(float64)
			if int(index) < 0 || int(index) >= len(current) {
				return nil, invalid("variants: thành phần của biến thể đang sai, chỉ sửa được trên trang quản trị")
			}
			byName := maps.Clone(component)
			delete(byName, "component_index")
			byName["mpn"] = current[int(index)]["mpn"]
			named[j] = byName
		}
		if len(named) > 0 {
			variants[i]["components"] = named
		}
	}
	return variants, nil
}

func componentsByIndex(variants []map[string]any) error {
	for _, variant := range variants {
		components, _ := variant["components"].([]any)
		indexed, used := make([]map[string]any, len(components)), map[int]bool{}
		for i, item := range components {
			component, _ := item.(map[string]any)
			mpn, _ := component["mpn"].(string)
			at := indexOfMPN(variants, mpn)
			quantity, counted := component["quantity"].(float64)
			switch {
			case at < 0:
				return invalid(fmt.Sprintf("variants: %v có thành phần %q không nằm trong sản phẩm; bỏ thành phần đó khỏi components trước", variant["mpn"], mpn))
			case used[at] || variant["mpn"] == mpn:
				return invalid(fmt.Sprintf("variants: %v có thành phần %q bị lặp hoặc là chính nó", variant["mpn"], mpn))
			case counted && quantity < 1:
				return invalid(fmt.Sprintf("variants: %v cần quantity từ 1", variant["mpn"]))
			}
			used[at] = true
			indexed[i] = map[string]any{"component_index": at, "quantity": 1}
			if counted {
				indexed[i]["quantity"] = quantity
			}
			if role := component["role"]; role != nil && role != "" {
				indexed[i]["role"] = role
			}
		}
		if len(indexed) == 0 {
			delete(variant, "components")
			continue
		}
		slices.SortFunc(indexed, func(a, b map[string]any) int {
			return cmp.Compare(a["component_index"].(int), b["component_index"].(int))
		})
		variant["components"] = indexed
	}
	return nil
}

func indexOfMPN(variants []map[string]any, mpn string) int {
	return slices.IndexFunc(variants, func(variant map[string]any) bool { return variant["mpn"] == mpn })
}

func hasDefault(variants []map[string]any) bool {
	return slices.ContainsFunc(variants, func(variant map[string]any) bool { return variant["is_default"] == true })
}
