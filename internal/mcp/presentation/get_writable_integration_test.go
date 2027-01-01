//go:build integration

package presentation_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	attributeapplication "github.com/u-huey/elc-go/internal/attribute/application"
	branchapplication "github.com/u-huey/elc-go/internal/branch/application"
	brandapplication "github.com/u-huey/elc-go/internal/brand/application"
	categoryapplication "github.com/u-huey/elc-go/internal/category/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	contactapplication "github.com/u-huey/elc-go/internal/contact/application"
	faqapplication "github.com/u-huey/elc-go/internal/faq/application"
	faqinfra "github.com/u-huey/elc-go/internal/faq/infrastructure"
	groupapplication "github.com/u-huey/elc-go/internal/group/application"
	hppageapplication "github.com/u-huey/elc-go/internal/hp-page/application"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	newsapplication "github.com/u-huey/elc-go/internal/news/application"
	pagedomain "github.com/u-huey/elc-go/internal/page/domain"
	productapplication "github.com/u-huey/elc-go/internal/product/application"
	projecttypeapplication "github.com/u-huey/elc-go/internal/project-type/application"
	projectapplication "github.com/u-huey/elc-go/internal/project/application"
	serviceapplication "github.com/u-huey/elc-go/internal/service/application"
)

var fillWritable = []string{
	`UPDATE branches SET maps_url = 'https://maps.google.com/x', maps_embed = '<iframe src="https://www.google.com/maps/embed"></iframe>', province_name = 'HCM', ward_name = 'Gò Vấp',
		postal_code = '700000', images = '[{"url":"https://cdn.example.com/cn.webp"}]', meta_title = 'SEO', meta_description = 'Mô tả',
		description = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-chi-nhanh'`,
	`UPDATE projects SET short_title = 'Ngắn', topic_labels = '{chủ đề}', images = '[{"url":"https://cdn.example.com/da.webp"}]', meta_title = 'SEO', meta_description = 'Mô tả',
		location = 'Quận 1', completed_at = '2026-01-02', completed_precision = 'day', ward = 'Gò Vấp', indoor_units = 4, capacity_hp = 2.5, airflow_m3h = 9, area_m2 = 10.5,
		floors = 2, duration_days = 3, warranty_months = 12, description = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}'
		WHERE slug = 'mcp-doc-du-an'`,
	`INSERT INTO project_service (project_id, service_id) SELECT p.id, s.id FROM projects p, services s WHERE p.slug = 'mcp-doc-du-an' AND s.slug = 'mcp-doc-dich-vu'`,
	`INSERT INTO project_category (project_id, category_id, condition) SELECT p.id, c.id, 'used' FROM projects p, categories c WHERE p.slug = 'mcp-doc-du-an' AND c.slug = 'mcp-doc-danh-muc'`,
	`UPDATE project_type SET image = 'https://cdn.example.com/loai.webp', meta_title = 'SEO', meta_description = 'Mô tả',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-loai'`,
	`INSERT INTO project_type_category (project_type_id, category_id) SELECT t.id, c.id FROM project_type t, categories c WHERE t.slug = 'mcp-doc-loai' AND c.slug = 'mcp-doc-danh-muc'`,
	`UPDATE product_lines SET description = 'Tả', mpn_prefixes = '{FT}', category_id = (SELECT id FROM categories WHERE slug = 'mcp-doc-danh-muc') WHERE code = 'mcp-doc-dong'`,
	`UPDATE hp_pages SET image_url = 'https://cdn.example.com/hp.webp', meta_title = 'SEO', meta_description = 'Mô tả', attribute_code = 'hp', attribute_values = '{1 HP}',
		category_ids = ARRAY(SELECT id FROM categories WHERE slug = 'mcp-doc-danh-muc'), brand_ids = ARRAY(SELECT id FROM brands WHERE slug = 'mcp-doc-hang'),
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-cong-suat'`,
	`UPDATE product_catalog_page SET meta_title = 'SEO', meta_description = 'Mô tả',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}'`,
	`UPDATE products SET highlights = '{êm}', topic_labels = '{chu-de:chon-mua}', meta_description = 'Mô tả' WHERE slug = 'mcp-doc-san-pham'`,
	`UPDATE product_variants SET gtin = '8930000000001', weight = 9.5 WHERE mpn = 'MCPDOC25'`,
	`WITH o AS (INSERT INTO product_options (product_id, name) SELECT id, 'Màu' FROM products WHERE slug = 'mcp-doc-san-pham' RETURNING id)
		INSERT INTO product_option_values (option_id, value) SELECT id, 'Trắng' FROM o`,
	`INSERT INTO product_variant_option_values (variant_id, option_value_id) SELECT v.id, ov.id FROM product_variants v, product_option_values ov
		JOIN product_options o ON o.id = ov.option_id JOIN products p ON p.id = o.product_id WHERE v.mpn = 'MCPDOC25' AND p.slug = 'mcp-doc-san-pham'`,
	`WITH part AS (INSERT INTO product_variants (product_id, mpn, sku, is_standalone, order_index) SELECT id, 'MCPDOC25-P', 'mcp-doc-part', false, 1
		FROM products WHERE slug = 'mcp-doc-san-pham' RETURNING id)
		INSERT INTO product_variant_components (parent_variant_id, component_variant_id, quantity) SELECT v.id, part.id, 2 FROM product_variants v, part WHERE v.mpn = 'MCPDOC25'`,
	`UPDATE attribute_definitions SET group_label = 'Chung', options = '{a,b}' WHERE code = 'mcp-doc-thuoc-tinh'`,
	`INSERT INTO category_attribute_definitions (category_id, attribute_definition_id) SELECT c.id, a.id FROM categories c, attribute_definitions a
		WHERE c.slug = 'mcp-doc-danh-muc' AND a.code = 'mcp-doc-thuoc-tinh'`,
	`UPDATE brands SET logo_url = 'https://cdn.example.com/logo.webp', warranty_policy = 'Bảo hành', meta_title = 'SEO', meta_description = 'Mô tả',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-hang'`,
	`UPDATE categories SET image_url = 'https://cdn.example.com/dm.webp', meta_description = 'Mô tả' WHERE slug = 'mcp-doc-danh-muc'`,
	`UPDATE group_categories SET image_url = 'https://cdn.example.com/nhom.webp', meta_title = 'SEO', meta_description = 'Mô tả',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-nhom'`,
	`UPDATE news SET short_title = 'Ngắn', topic_labels = '{máy lạnh}', category_id = (SELECT id FROM categories WHERE slug = 'mcp-doc-danh-muc')
		WHERE slug = 'mcp-doc-tin'`,
	`UPDATE pages SET short_title = 'Ngắn', meta_title = 'SEO', meta_description = 'Mô tả',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-trang'`,
	`UPDATE services SET short_title = 'Ngắn', meta_title = 'SEO', meta_description = 'Mô tả', description = 'Tóm tắt',
		labels = '{nhãn}', topic_labels = '{chủ đề}', brief_prompts = '{Diện tích?}', images = '[{"url":"https://cdn.example.com/dv.webp"}]',
		brief_fields = '[{"key":"so_phong","label":"Số phòng","kind":"number","unit":"phòng"}]',
		content = '{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân"}]}]}' WHERE slug = 'mcp-doc-dich-vu'`,
	`INSERT INTO service_categories (service_id, category_id) SELECT s.id, c.id FROM services s, categories c
		WHERE s.slug = 'mcp-doc-dich-vu' AND c.slug = 'mcp-doc-danh-muc'`,
}

func TestGetReturnsEveryWritableFieldAndExactTime(t *testing.T) {
	r := startReader(t, "user")
	t.Cleanup(func() { r.gateway.exec(t, emptyCatalogPage) })
	for _, statement := range fillWritable {
		r.gateway.exec(t, statement)
	}
	for kind, c := range map[string]struct {
		request any
		table   string
		query   string
		include []string
	}{
		"news":         {newsapplication.UpdateNewsRequest{}, "news", "mcpdoc da dang", []string{"body", "seo", "images"}},
		"page":         {pagedomain.UpdatePageInput{}, "pages", "mcpdoc", []string{"body", "seo"}},
		"service":      {serviceapplication.UpdateServiceRequest{}, "services", "mcpdoc", []string{"body", "seo", "images"}},
		"attribute":    {attributeapplication.CreateAttributeDefinitionRequest{}, "attribute_definitions", "mcpdoc", []string{}},
		"brand":        {brandapplication.UpdateBrandRequest{}, "brands", "mcpdoc", []string{"body", "seo"}},
		"category":     {categoryapplication.UpdateCategoryRequest{}, "categories", "mcpdoc", []string{"body", "seo"}},
		"group":        {groupapplication.UpdateGroupRequest{}, "group_categories", "mcpdoc", []string{"body", "seo"}},
		"product_line": {productapplication.ProductLineCreate{}, "product_lines", "mcpdoc", []string{}},
		"hp_page":      {hppageapplication.UpdateHpPageRequest{}, "hp_pages", "mcpdoc", []string{"body", "seo"}},
		"catalog_page": {productapplication.UpdateCatalogPageRequest{}, "product_catalog_page", "", []string{"body", "seo"}},
		"project":      {projectapplication.UpdateProjectRequest{}, "projects", "mcpdoc", []string{"body", "seo", "images"}},
		"project_type": {projecttypeapplication.UpdateProjectTypeRequest{}, "project_type", "mcpdoc", []string{"body", "seo"}},
		"branch":       {branchapplication.UpdateBranchRequest{}, "branches", "mcpdoc", []string{"body", "seo", "images"}},
		"contact":      {contactapplication.UpdateContactRequest{}, "contacts", "mcpdoc", []string{}},
		"faq":          {faqapplication.CreateFAQRequest{}, "faqs", "mcpdoc", []string{}},
		"product":      {productapplication.UpdateProductRequest{}, "products", "mcpdoc", []string{"body", "seo", "images", "variants"}},
	} {
		item := r.open(kind, c.query, c.include...)
		writable := changes.JSONFields(reflect.TypeOf(c.request))
		if kind == "project" {
			writable = map[string]reflect.Type{}
			for _, field := range domain.WriteFields(kind) {
				writable[field.Name] = nil
			}
		}
		readable := map[string]any{"title": item["name"], "question": item["name"], "content": item["body"], "description": item["body"]}
		if kind == "product" {
			variants, _ := item["variants"].([]any)
			variant, _ := variants[0].(map[string]any)
			for key := range domain.VariantKeys {
				if variant[key] == nil && key != "remove" {
					t.Errorf("variant %s can be written but not read: %v", key, variant)
				}
			}
		}
		for name, value := range item {
			readable[name] = value
		}
		if seo, ok := item["seo"].(map[string]any); ok {
			readable["meta_title"], readable["meta_description"] = seo["meta_title"], seo["meta_description"]
		}
		for field := range writable {
			if readable[field] == nil {
				t.Errorf("%s: %s can be written but not read", kind, field)
			}
		}

		var stored time.Time
		if err := r.gateway.pool.QueryRow(context.Background(), "SELECT updated_at FROM "+c.table+" x WHERE COALESCE(to_jsonb(x)->>'id', $1) = $1", item["id"]).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		shown, _ := item["updated_at"].(string)
		if read, err := time.Parse(time.RFC3339Nano, shown); err != nil || !read.Equal(stored) || !strings.HasSuffix(shown, "Z") {
			t.Errorf("%s: updated_at = %q, stored %s", kind, shown, stored.UTC().Format(time.RFC3339Nano))
		}
	}
}

func TestGetFAQsInTheOrderReorderExpects(t *testing.T) {
	r := startReader(t, "user")
	r.gateway.exec(t, `INSERT INTO faqs (owner_type, owner_id, question, answer, is_published, order_index, created_at)
		SELECT 'news', id, 'Mcpdoc câu ' || n, 'Đáp', false, 0, now() - n * interval '1 minute'
		FROM news, generate_series(1, 3) n WHERE slug = 'mcp-doc-tin'`)
	if light := r.open("news", "mcpdoc da dang"); light["faqs"] != nil {
		t.Errorf("faqs returned without include: %v", light["faqs"])
	}
	news := r.open("news", "mcpdoc da dang", "faqs")

	owner, _ := news["id"].(string)
	locked, err := faqinfra.NewPostgresFAQRepository(r.gateway.pool).LockOwner(context.Background(), owner)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]any, len(locked))
	for i, faq := range locked {
		want[i] = map[string]any{
			"id": faq.ID(), "question": faq.Question(), "order_index": faq.OrderIndex(),
			"is_published": faq.IsPublished(), "updated_at": faq.UpdatedAt().UTC().Format("2006-01-02T15:04:05.000000Z"),
		}
	}
	if len(want) != 4 || asJSON(news["faqs"]) != asJSON(want) {
		t.Errorf("faqs = %v\nwant %v", news["faqs"], want)
	}
}
