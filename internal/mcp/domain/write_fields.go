package domain

import (
	"slices"

	newsdomain "github.com/u-huey/elc-go/internal/news/domain"
	"github.com/u-huey/elc-go/internal/platform/seo"
	"github.com/u-huey/elc-go/internal/platform/shorttitle"
	"github.com/u-huey/elc-go/internal/platform/titlealign"
	servicedomain "github.com/u-huey/elc-go/internal/service/domain"
)

type WriteField struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Actions     []string `json:"actions"`
	RequiredFor []string `json:"required_for,omitempty"`
	Max         int      `json:"max,omitempty"`
	Options     []string `json:"options,omitempty"`
	Note        string   `json:"note,omitempty"`
	nullable    bool
}

var (
	onCreate      = []string{actionCreate}
	onReorder     = []string{ActionReorder}
	onSave        = []string{actionCreate, actionUpdate}
	onCreateOrder = []string{actionCreate, ActionReorder}
)

var (
	shortTitleField = WriteField{Name: "short_title", Kind: "text", Actions: onSave, Max: shorttitle.Max}
	titleAlignField = WriteField{Name: "title_align", Kind: "text", Actions: onSave, Options: []string{titlealign.Left, titlealign.Center, titlealign.Right}}
	imagesField     = WriteField{Name: "images", Kind: "image[]", Actions: onSave, Note: "mỗi ảnh: url, alt, caption; thay cả danh sách; ảnh mới phải đã tải lên máy ảnh ELC; không gửi alt, caption thì giữ chữ cũ của cùng url"}
	topicField      = WriteField{Name: "topic_labels", Kind: "text[]", Actions: onSave, Note: "thay cả danh sách; tối đa một nhãn chu-de:"}
	publishedField  = WriteField{Name: "is_published", Kind: "boolean", Actions: onSave, Note: "tạo mà không gửi thì là bản nháp"}
	metaTitleField  = WriteField{Name: "meta_title", Kind: "text", Actions: onSave, Max: seo.MaxMetaTitleLength}
	metaDescField   = WriteField{Name: "meta_description", Kind: "text", Actions: onSave, Max: seo.MaxMetaDescriptionLength}
	orderField      = WriteField{Name: "order_index", Kind: "integer", Actions: onSave}
)

var writeFields = map[string][]WriteField{
	"brand": brandFields, "category": categoryFields, "group": groupFields, "attribute": attributeFields,
	"product_line": productLineFields, "hp_page": hpPageFields, "catalog_page": catalogPageFields,
	"product": productFields,
	"project": slices.Concat(projectFields, projectFactFields), "project_type": projectTypeFields,
	"branch": branchFields, "contact": contactFields,
	URLType:      urlFields,
	TypeRedirect: redirectFields, TypeRelease: releaseFields,
	"news": {
		{Name: "title", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: newsdomain.MaxTitleLength},
		{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate, Max: newsdomain.MaxSlugLength, Note: "chữ thường, số, gạch ngang"},
		shortTitleField, titleAlignField,
		{Name: "excerpt", Kind: "text", Actions: onSave},
		imagesField,
		{Name: "category_id", Kind: "id", Actions: onSave, Note: `id lấy từ find type category; khi update, "" là bỏ danh mục; create thì không gửi`},
		topicField, publishedField, metaTitleField, metaDescField, orderField,
	},
	"page": {
		{Name: "title", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		shortTitleField, titleAlignField, publishedField, metaTitleField, metaDescField, orderField,
	},
	"service": {
		{Name: "title", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "slug", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		shortTitleField, titleAlignField,
		{Name: "description", Kind: "text", Actions: onSave},
		{Name: "line", Kind: "text", Actions: onSave, Options: []string{servicedomain.LineThiCong, servicedomain.LineDichVu}},
		{Name: "labels", Kind: "text[]", Actions: onSave},
		{Name: "brief_prompts", Kind: "text[]", Actions: onSave},
		{Name: "brief_fields", Kind: "brief_field[]", Actions: onSave, Note: "thông tin hỏi khách: key, label, kind (text, number, choice, yesno, area), unit (chỉ number), options (chỉ choice); giữ nguyên key cũ khi đổi label"},
		{Name: "category_ids", Kind: "id[]", Actions: onSave, Note: "id lấy từ find type category"},
		topicField, imagesField, publishedField, metaTitleField, metaDescField, orderField,
	},
	"faq": {
		{Name: "question", Kind: "text", Actions: onSave, RequiredFor: onCreate},
		{Name: "answer", Kind: "text", Actions: onSave, RequiredFor: onCreate, Note: "chữ thuần, không HTML hay Markdown"},
		orderField, publishedField,
		{Name: "owner_type", Kind: "text", Actions: onCreateOrder, RequiredFor: onCreateOrder, Options: FAQOwnerTypes, Note: "type của mục chứa câu hỏi"},
		{Name: "owner_id", Kind: "id", Actions: onCreate, RequiredFor: onCreate, Note: "reorder thì gửi id này ở tham số id"},
		{Name: "ids", Kind: "id[]", Actions: onReorder, RequiredFor: onReorder, Note: "đủ mọi câu, theo thứ tự mới"},
		{Name: "expected_ids", Kind: "id[]", Actions: onReorder, RequiredFor: onReorder, Note: "thứ tự đang thấy, lấy từ get include faqs"},
	},
}

var FAQOwnerTypes = []string{"news", "page", "service", "project", "product", "brand", "category", "group", "hp_page", "branch"}

func (f WriteField) clearable() bool {
	return f.nullable || f.Kind == "id" && len(f.RequiredFor) == 0
}

func WriteFields(contentType string) []WriteField {
	return writeFields[contentType]
}

func HasArticle(contentType string) bool {
	return slices.Contains([]string{"news", "page", "service", "brand", "category", "group", "hp_page", "catalog_page", "product", "project", "project_type", "branch"}, contentType)
}
