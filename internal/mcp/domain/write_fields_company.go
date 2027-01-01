package domain

import contactdomain "github.com/u-huey/elc-go/internal/contact/domain"

var contactTypes = []string{"phone", "email", "facebook", "messenger", "zalo", "tiktok", "youtube", "website"}

var (
	nameAlignField = WriteField{Name: "name_align", Kind: "text", Actions: onSave, Options: titleAlignField.Options}
	branchFields   = []WriteField{
		{Name: "name", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: 100},
		{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: 100, Note: "chữ thường, số, gạch ngang"},
		nameAlignField,
		{Name: "address", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "phone", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "email", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "maps_url", Kind: "text", Actions: onSave, RequiredFor: onCreate, Note: "link Google Maps, phải là https"},
		{Name: "maps_embed", Kind: "text", Actions: onSave, RequiredFor: onCreate, Note: "đúng một thẻ iframe lấy từ Google Maps, mục Nhúng bản đồ"},
		{Name: "province_name", Kind: "text", Actions: onSave},
		{Name: "ward_name", Kind: "text", Actions: onSave},
		{Name: "postal_code", Kind: "text", Actions: onSave},
		imagesField,
		{Name: "is_published", Kind: "boolean", Actions: onSave, Note: "tạo mà không gửi thì là ẩn"},
		orderField, metaTitleField, metaDescField,
	}
	contactFields = []WriteField{
		{Name: "type", Kind: "text", Actions: onSave, RequiredFor: onCreate, Options: contactTypes},
		{Name: "value", Kind: "text", Actions: onSave, RequiredFor: onCreate, Note: "số, email, tên tài khoản hoặc link; tiktok, youtube, website phải là link đầy đủ"},
		{Name: "label", Kind: "text", Actions: onSave, Max: contactdomain.MaxLabelLength},
		{Name: "is_active", Kind: "boolean", Actions: onSave, Note: "tạo mà không gửi thì là ẩn"},
		orderField,
	}
)
