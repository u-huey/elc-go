package domain

import attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"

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
	attributeFields = []WriteField{
		{Name: "code", Kind: "text", Actions: onCreate, RequiredFor: onCreate, Note: "mã không đổi được sau khi tạo"},
		{Name: "data_type", Kind: "text", Actions: onCreate, RequiredFor: onCreate, Options: attributeDataTypes, Note: "không đổi được sau khi tạo"},
		nameField,
		{Name: "group_label", Kind: "text", Actions: onSave, Note: "tên nhóm thông số trên trang sản phẩm"},
		{Name: "unit", Kind: "text", Actions: onSave},
		{Name: "options", Kind: "text[]", Actions: onSave, Note: "các giá trị được chọn của select, multiselect; thay cả danh sách"},
		orderField,
		{Name: "is_required", Kind: "boolean", Actions: onSave, Note: "true: sản phẩm thiếu thông số này sẽ không lưu được"},
		{Name: "category_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type category; thay cả danh sách; [] hoặc tạo mà không gửi là áp dụng cho mọi danh mục, không phải gỡ hết"},
	}
	attributeDataTypes = []string{
		attributedomain.DataTypeNumber, attributedomain.DataTypeText, attributedomain.DataTypeBoolean,
		attributedomain.DataTypeSelect, attributedomain.DataTypeMultiselect,
	}
)

var typeNotes = map[string]string{
	"brand":     "Không có bản nháp: duyệt tạo là hiện ngay.",
	"attribute": "Không có bản nháp: duyệt tạo là có hiệu lực ngay.",
	"product":   "Không có bản nháp: duyệt tạo là hiện ngay. archive là ngừng bán, trang vẫn còn; unarchive là mở bán lại. Danh mục có thông số is_required mà sản phẩm thiếu thì không lưu được.",
	"category":  "delete gỡ danh mục khỏi loại công trình; restore không gắn lại. Muốn ẩn thì gửi is_hidden.",
	"group":     "delete xoá luôn mọi danh mục trong nhóm; restore nhóm không đưa danh mục về. Muốn ẩn thì gửi is_hidden.",

	"product_line": "Không có bản nháp: duyệt tạo là có hiệu lực ngay.",
	"hp_page":      "Không có bản nháp: duyệt tạo là hiện ngay. Phải còn ít nhất một bộ lọc: attribute_code kèm attribute_values, category_ids hoặc brand_ids.",
	"catalog_page": "Trang Tất cả sản phẩm, chỉ có một; id lấy từ find type catalog_page.",
	"project":      "Không đưa tên khách cá nhân vào tiêu đề, bài hay chú thích ảnh; tên khách, lời chứng thực chỉ sửa trên trang quản trị. Bật is_published cần đủ: loại công trình, dịch vụ, tỉnh, hãng, thiết bị kèm tình trạng, số thiết bị, ít nhất 3 ảnh đều có alt.",
	"project_type": "Không có bản nháp: duyệt tạo là hiện ngay. delete làm mọi dự án thuộc loại này mất loại công trình; tạo lại loại không gắn lại, và không có restore.",
	"branch":       "delete là mất hẳn: confirm_name phải gõ lại đúng name; muốn ẩn tạm thì tắt is_published.",
	"contact":      "delete là mất hẳn: confirm_name phải gõ lại đúng value; muốn ẩn tạm thì tắt is_active.",
	URLType:        urlNote,
	TypeRedirect:   "Lưu ngay vào nháp chung: chưa có hiệu lực, chưa ai duyệt, phải đưa lên bằng redirect_release. Xoá hoặc tắt chuyển hướng thì đường dẫn cũ thành 410 nếu không còn nội dung nào ở đó. Bỏ dòng nháp, khôi phục phiên bản chỉ làm trên trang quản trị.",
	TypeRelease:    "Đưa lên toàn bộ nháp, gồm cả dòng của người khác: đọc hết drafts và nói với người dùng trước khi gửi. Id cố định, lấy từ find type redirect_release. Sửa yêu cầu đang mở chỉ đổi được note.",
}

func TypeNote(contentType string) string {
	return typeNotes[contentType]
}
