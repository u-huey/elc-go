package domain

import (
	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
)

var (
	catalogPageRules = []WriteRule{{actionUpdate, "catalog_page", changes.ActionUpdate, authdomain.CanWriteContent}}

	productLineFields = []WriteField{
		{Name: "brand_id", Kind: "id", Actions: onCreate, RequiredFor: onCreate, Note: "id lấy từ find type brand; không đổi được sau khi tạo"},
		{Name: "code", Kind: "text", Actions: onCreate, RequiredFor: onCreate, Note: "mã ngắn, không trùng trong cùng thương hiệu; không đổi được sau khi tạo"},
		nameField,
		{Name: "category_id", Kind: "id", Actions: onSave, Note: `id lấy từ find type category; khi update, "" là bỏ danh mục; create thì không gửi`},
		{Name: "tier_rank", Kind: "integer", Actions: onSave, Note: "thứ tự phân khúc, số nhỏ hiện trước"},
		{Name: "description", Kind: "text", Actions: onSave, Note: "chữ thuần, không HTML hay Markdown"},
		{Name: "mpn_prefixes", Kind: "text[]", Actions: onSave, Note: "các đầu mã hãng nhận ra dòng này; thay cả danh sách"},
	}
	hpPageFields = []WriteField{
		nameField, slugField, coverField, orderField,
		{Name: "attribute_code", Kind: "text", Actions: onSave, nullable: true, Note: `code của thuộc tính để lọc sản phẩm, lấy từ find type attribute; "" là bỏ lọc theo thuộc tính`},
		{Name: "attribute_values", Kind: "text[]", Actions: onSave, Note: "các giá trị của attribute_code, viết đúng như trên sản phẩm; thay cả danh sách"},
		{Name: "category_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type category; thay cả danh sách"},
		{Name: "brand_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type brand; thay cả danh sách"},
		metaTitleField, metaDescField,
	}
	catalogPageFields = []WriteField{metaTitleField, metaDescField}
)
