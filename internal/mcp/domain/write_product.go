package domain

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

const (
	attributeValuesField = "attribute_values"
	attributeIDKey       = "attribute_definition_id"
)

var productFields = []WriteField{
	nameField, slugField,
	{Name: "category_id", Kind: "id", Actions: onSave, RequiredFor: onCreate, Note: "id lấy từ find type category; đổi danh mục thì thông số phải hợp với danh mục mới"},
	{Name: "brand_id", Kind: "id", Actions: onSave, RequiredFor: onCreate, Note: "id lấy từ find type brand"},
	{Name: "name_align", Kind: "text", Actions: onSave, Options: titleAlignField.Options},
	{Name: "product_line_id", Kind: "id", Actions: onSave, Note: `id lấy từ find type product_line; khi update, "" là bỏ dòng sản phẩm; create thì không gửi`},
	{Name: "highlights", Kind: "text[]", Actions: onSave, Note: "đặc điểm nổi bật; thay cả danh sách"},
	{Name: topicField.Name, Kind: topicField.Kind, Actions: onSave, Note: topicField.Note + "; không nhận nhãn he:, hang: vì suy ra từ danh mục và hãng"},
	imagesField, featuredField, orderField,
	{Name: attributeValuesField, Kind: "attribute_value[]", Actions: onSave, Note: "thông số: attribute_definition_id (lấy từ get hoặc find type attribute) và đúng một trong value_number, value_boolean, value_text (text, select), value_options (multiselect) theo data_type; chỉ gửi thông số cần đổi, không nhắc tới là giữ nguyên; bỏ thì gửi remove: true"},
	metaTitleField, metaDescField,
}

func CompleteProduct(patch map[string]any, shown json.RawMessage) error {
	var current struct {
		AttributeValues []map[string]any `json:"attribute_values"`
	}
	if len(shown) > 0 {
		if err := json.Unmarshal(shown, &current); err != nil {
			return err
		}
	}
	if sent, given := patch[attributeValuesField].([]any); given {
		values, err := completeAttributeValues(sent, current.AttributeValues)
		if err != nil {
			return err
		}
		patch[attributeValuesField] = values
	}
	return nil
}

func completeAttributeValues(sent []any, current []map[string]any) ([]map[string]any, error) {
	values, seen := append([]map[string]any{}, current...), map[string]bool{}
	for i, item := range sent {
		path := fmt.Sprintf("%s[%d]", attributeValuesField, i)
		object, _ := item.(map[string]any)
		value := maps.Clone(object)
		id, _ := value[attributeIDKey].(string)
		id = strings.ToLower(id)
		removes := value["remove"] == true
		delete(value, "remove")
		delete(value, attributeIDKey)
		at := slices.IndexFunc(values, func(v map[string]any) bool { return v[attributeIDKey] == id })
		switch {
		case id == "":
			return nil, invalid(path + "." + attributeIDKey + ": thiếu")
		case seen[id]:
			return nil, invalid(path + ": trùng thông số trong một lần gửi")
		case removes && len(value) > 0 || !removes && len(value) != 1 || value["value_text"] == "":
			return nil, invalid(path + ": gửi đúng một value_* có giá trị, hoặc remove: true")
		case removes && at < 0:
			return nil, invalid(path + ": sản phẩm không có thông số này để bỏ")
		}
		seen[id], value[attributeIDKey] = true, id
		switch {
		case removes:
			values = slices.Delete(values, at, at+1)
		case at < 0:
			values = append(values, value)
		default:
			values[at] = value
		}
	}
	return values, nil
}

func DropUnchangedTrees(contentType string, current, payload json.RawMessage) (json.RawMessage, error) {
	if contentType != "product" {
		return payload, nil
	}
	changes, err := DiffChange(current, payload)
	if err != nil {
		return nil, err
	}
	var kept map[string]json.RawMessage
	if err := json.Unmarshal(payload, &kept); err != nil {
		return nil, err
	}
	changed := func(name string) bool {
		return slices.ContainsFunc(changes, func(c FieldChange) bool { return c.Field == name })
	}
	if !changed(attributeValuesField) {
		delete(kept, attributeValuesField)
	}
	if !changed("options") && !changed("variants") {
		delete(kept, "options")
		delete(kept, "variants")
	}
	return json.Marshal(kept)
}
