package domain

const imageURLKind = "image_url"

var (
	nameField     = WriteField{Name: "name", Kind: "text", Actions: onSave, RequiredFor: onCreate}
	slugField     = WriteField{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate}
	featuredField = WriteField{Name: "is_featured", Kind: "boolean", Actions: onSave}
	hiddenField   = WriteField{Name: "is_hidden", Kind: "boolean", Actions: onSave, Note: "tạo mà không gửi thì hiện ngay khi được duyệt"}
	coverField    = WriteField{Name: "image_url", Kind: imageURLKind, Actions: onSave, Note: imageURLNote}
	groupField    = WriteField{Name: "group_id", Kind: "id", Actions: onSave, Note: `id lấy từ find type group; khi update, "" là bỏ khỏi nhóm; create thì không gửi`}
)

const imageURLNote = `ảnh mới phải đã tải lên máy ảnh ELC; "" là bỏ ảnh`

var (
	brandFields = []WriteField{
		nameField, slugField,
		{Name: "logo_url", Kind: imageURLKind, Actions: onSave, Note: imageURLNote},
		featuredField, orderField,
		{Name: "warranty_policy", Kind: "text", Actions: onSave, Note: "hiện ở mọi sản phẩm của thương hiệu"},
		metaTitleField, metaDescField,
	}
	categoryFields = []WriteField{
		nameField, slugField, groupField, coverField, featuredField, hiddenField, orderField, metaTitleField, metaDescField,
	}
	groupFields = []WriteField{
		nameField, slugField, coverField, featuredField, hiddenField, orderField, metaTitleField, metaDescField,
	}
)

var typeNotes = map[string]string{
	"brand":    "Không có bản nháp: duyệt tạo là hiện ngay.",
	"category": "delete gỡ danh mục khỏi loại công trình; restore không gắn lại. Muốn ẩn thì gửi is_hidden.",
	"group":    "delete xoá luôn mọi danh mục trong nhóm; restore nhóm không đưa danh mục về. Muốn ẩn thì gửi is_hidden.",
}

func TypeNote(contentType string) string {
	return typeNotes[contentType]
}
