package domain

import projectdomain "github.com/u-huey/elc-go/internal/project/domain"

const keepClientsOut = "không ghi tên khách cá nhân"

var (
	projectFields = []WriteField{
		{Name: "title", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: 200, Note: keepClientsOut},
		{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: 200},
		shortTitleField, titleAlignField,
		{Name: "images", Kind: "project_image[]", Actions: onSave, Note: imagesField.Note + "; role: before, during, after hoặc bỏ trống; " + keepClientsOut + " trong chú thích"},
		topicField, featuredField, publishedField, orderField,
		{Name: "project_type_id", Kind: "id", Actions: onSave, Note: `id lấy từ find type project_type; khi update, "" là bỏ loại; create thì không gửi`},
		{Name: "service_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type service; thay cả danh sách"},
		{Name: "categories", Kind: "project_category[]", Actions: onSave, Note: "thiết bị đã lắp, mỗi mục: category_id (find type category), condition (new, used); thay cả danh sách"},
		{Name: "location", Kind: "text", Actions: onSave, Note: "địa danh viết tự do; tỉnh, phường hiện hành gửi ở province, ward"},
		{Name: "completed_at", Kind: "date", Actions: onSave, nullable: true, Note: `YYYY-MM-DD; khi update, "" là xoá trắng`},
		metaTitleField, metaDescField,
	}
	projectFactFields = []WriteField{
		{Name: "province", Kind: "text", Actions: onSave, Max: 100},
		{Name: "ward", Kind: "text", Actions: onSave, Max: 100},
		{Name: "completed_precision", Kind: "text", Actions: onSave, Note: "ngày hoàn thành biết tới đâu", Options: []string{
			projectdomain.PrecisionDay, projectdomain.PrecisionMonth, projectdomain.PrecisionYear, projectdomain.PrecisionUnknown}},
		factNumber("indoor_units", "integer"), factNumber("capacity_hp", "number"), factNumber("airflow_m3h", "integer"),
		factNumber("area_m2", "number"), factNumber("floors", "integer"), factNumber("duration_days", "integer"), factNumber("warranty_months", "integer"),
		{Name: "brands", Kind: "text[]", Actions: onSave, Note: "tên các hãng thiết bị; thay cả danh sách"},
	}
	projectTypeFields = []WriteField{
		nameField, slugField,
		{Name: "image", Kind: imageURLKind, Actions: onSave, Note: imageURLNote},
		featuredField, orderField,
		{Name: "category_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type category; thay cả danh sách"},
		metaTitleField, metaDescField,
	}
)

func factNumber(name, kind string) WriteField {
	return WriteField{Name: name, Kind: kind, Actions: onSave, nullable: true, Note: `lớn hơn 0, không biết thì không gửi; khi update, "" là xoá trắng`}
}
