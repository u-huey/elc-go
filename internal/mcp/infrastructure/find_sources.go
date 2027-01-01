package infrastructure

import productapplication "github.com/u-huey/elc-go/internal/product/application"

type findSource struct {
	dateField string
	sql       string
}

const (
	publishState = `CASE WHEN x.deleted_at IS NOT NULL THEN 'deleted' WHEN x.is_published THEN 'published' ELSE 'draft' END`
	catalogState = `CASE WHEN x.deleted_at IS NOT NULL THEN 'deleted' ELSE 'published' END`
	hiddenState  = `CASE WHEN x.deleted_at IS NOT NULL THEN 'deleted' WHEN x.is_hidden THEN 'draft' ELSE 'published' END`
	shownState   = `CASE WHEN x.is_published THEN 'published' ELSE 'draft' END`
)

var findSources = map[string]findSource{
	"news": {"updated_at", `
		SELECT x.id::text AS id, 'news' AS tbl, x.title AS name, ` + publishState + ` AS state,
			x.updated_at AS dated, x.title AS search, '{}'::jsonb AS extra
		FROM news x`},
	"page": {"updated_at", `
		SELECT x.id::text AS id, 'pages' AS tbl, x.title AS name, ` + publishState + ` AS state,
			x.updated_at AS dated, x.title AS search, '{}'::jsonb AS extra
		FROM pages x`},
	"service": {"updated_at", `
		SELECT x.id::text AS id, 'services' AS tbl, x.title AS name, ` + publishState + ` AS state,
			x.updated_at AS dated, x.title AS search, jsonb_build_object('line', x.line) AS extra
		FROM services x`},
	"project": {"updated_at", `
		SELECT x.id::text AS id, 'projects' AS tbl, x.title AS name, ` + publishState + ` AS state,
			x.updated_at AS dated, concat_ws(' ', x.title, x.province, t.name) AS search,
			jsonb_build_object('project_type', t.name, 'province', x.province) AS extra
		FROM projects x LEFT JOIN project_type t ON t.id = x.project_type_id`},
	"project_type": {"updated_at", `
		SELECT x.id::text AS id, 'project_type' AS tbl, x.name AS name, ` + catalogState + ` AS state,
			x.updated_at AS dated, x.name AS search, '{}'::jsonb AS extra
		FROM project_type x`},
	"product": {"updated_at", `
		SELECT x.id::text AS id, 'products' AS tbl, x.name AS name,
			CASE WHEN x.deleted_at IS NOT NULL THEN 'deleted' ELSE x.status::text END AS state,
			x.updated_at AS dated, concat_ws(' ', x.name, x.variant_mpns, b.name) AS search,
			jsonb_build_object('brand', b.name, 'category', c.name, 'mpns', x.variant_mpns,
				'price_min', NULLIF(x.price_min, 0), 'price_max', NULLIF(x.price_max, 0), 'stock', x.display_stock_status) AS extra
		FROM products x JOIN brands b ON b.id = x.brand_id JOIN categories c ON c.id = x.category_id`},
	"product_line": {"updated_at", `
		SELECT x.id::text AS id, 'product_lines' AS tbl, x.name AS name, ` + catalogState + ` AS state,
			x.updated_at AS dated, concat_ws(' ', x.name, x.code, b.name) AS search,
			jsonb_build_object('code', x.code, 'brand', b.name) AS extra
		FROM product_lines x JOIN brands b ON b.id = x.brand_id`},
	"brand": {"updated_at", `
		SELECT x.id::text AS id, 'brands' AS tbl, x.name AS name, ` + catalogState + ` AS state,
			x.updated_at AS dated, x.name AS search, '{}'::jsonb AS extra
		FROM brands x`},
	"category": {"updated_at", `
		SELECT x.id::text AS id, 'categories' AS tbl, x.name AS name, ` + hiddenState + ` AS state,
			x.updated_at AS dated, x.name AS search, jsonb_build_object('group', g.name) AS extra
		FROM categories x LEFT JOIN group_categories g ON g.id = x.group_id`},
	"group": {"updated_at", `
		SELECT x.id::text AS id, 'group_categories' AS tbl, x.name AS name, ` + hiddenState + ` AS state,
			x.updated_at AS dated, x.name AS search, '{}'::jsonb AS extra
		FROM group_categories x`},
	"attribute": {"updated_at", `
		SELECT x.id::text AS id, 'attribute_definitions' AS tbl, x.name AS name, ` + catalogState + ` AS state,
			x.updated_at AS dated, concat_ws(' ', x.name, x.code) AS search,
			jsonb_build_object('code', x.code, 'data_type', x.data_type, 'unit', x.unit) AS extra
		FROM attribute_definitions x`},
	"hp_page": {"updated_at", `
		SELECT x.id::text AS id, 'hp_pages' AS tbl, x.name AS name, ` + catalogState + ` AS state,
			x.updated_at AS dated, x.name AS search, '{}'::jsonb AS extra
		FROM hp_pages x`},
	"catalog_page": {"updated_at", `
		SELECT '` + productapplication.CatalogPageID + `' AS id, 'product_catalog_page' AS tbl, 'Trang Tất cả sản phẩm' AS name, 'published' AS state,
			x.updated_at AS dated, 'Trang Tất cả sản phẩm' AS search, '{}'::jsonb AS extra
		FROM product_catalog_page x`},
	"branch": {"updated_at", `
		SELECT x.id::text AS id, 'branches' AS tbl, x.name AS name, ` + publishState + ` AS state,
			x.updated_at AS dated, concat_ws(' ', x.name, x.address) AS search,
			jsonb_build_object('address', x.address) AS extra
		FROM branches x`},
	"contact": {"updated_at", `
		SELECT x.id::text AS id, 'contacts' AS tbl, COALESCE(x.label, x.type) AS name,
			CASE WHEN x.is_active THEN 'published' ELSE 'draft' END AS state,
			NULL::timestamptz AS dated, concat_ws(' ', x.type, x.label, x.value) AS search,
			jsonb_build_object('channel', x.type, 'value', x.value) AS extra
		FROM contacts x`},
	"faq": {"updated_at", `
		SELECT x.id::text AS id, 'faqs' AS tbl, x.question AS name, ` + shownState + ` AS state,
			x.updated_at AS dated, x.question AS search,
			jsonb_build_object('owner_type', x.owner_type, 'owner_id', x.owner_id) AS extra
		FROM faqs x`},
	"review": {"created_at", `
		SELECT x.id::text AS id, 'reviews' AS tbl, NULL::text AS name, ` + shownState + ` AS state,
			x.created_at AS dated, COALESCE(p.name, j.title, s.title, n.title) AS search,
			jsonb_build_object('rating', x.rating, 'about', COALESCE(p.name, j.title, s.title, n.title),
				'untrusted_comment', x.comment) AS extra
		FROM reviews x
		LEFT JOIN products p ON p.id = x.product_id LEFT JOIN projects j ON j.id = x.project_id
		LEFT JOIN services s ON s.id = x.service_id LEFT JOIN news n ON n.id = x.news_id`},
	"redirect": {"updated_at", `
		SELECT x.id::text AS id, 'redirects' AS tbl, x.from_path AS name, NULL::text AS state,
			x.updated_at AS dated, concat_ws(' ', x.from_path, x.to_path) AS search,
			jsonb_build_object('to', x.to_path, 'active', x.is_active, 'source', x.source) AS extra
		FROM redirects x`},
	"url": {"changed_at", `
		SELECT x.path AS id, 'urls' AS tbl, NULL::text AS name, x.status AS state,
			x.changed_at AS dated, x.path AS search,
			jsonb_build_object('target', x.target, 'content_type', x.entity_table, 'content_id', x.entity_id) AS extra
		FROM urls x`},
	"lead": {"created_at", `
		SELECT x.id::text AS id, 'inquiries' AS tbl, NULL::text AS name, x.status::text AS state,
			x.created_at AS dated, '' AS search, ` + leadFields + ` AS extra
		FROM inquiries x`},
}

const leadFields = `jsonb_build_object(
	'lead_type', x.lead_type, 'channel', x.channel,
	'product', (SELECT name FROM products WHERE id = x.product_id),
	'service', (SELECT title FROM services WHERE id = x.service_id),
	'project', (SELECT title FROM projects WHERE id = x.project_id),
	'untrusted_sub_type', CASE WHEN COALESCE(x.sub_type, '') = '' THEN NULL
		WHEN EXISTS (SELECT 1 FROM categories WHERE slug = x.sub_type)
			OR EXISTS (SELECT 1 FROM services WHERE slug = x.sub_type)
			OR EXISTS (SELECT 1 FROM project_type WHERE slug = x.sub_type) THEN x.sub_type
		ELSE 'khác' END,
	'untrusted_source', CASE WHEN COALESCE(x.utm_source, '') = '' THEN NULL
		WHEN lower(x.utm_source) IN ('google', 'bing', 'coccoc', 'facebook', 'fb', 'instagram', 'zalo',
			'tiktok', 'youtube', 'chatgpt.com', 'perplexity', 'gemini') THEN lower(x.utm_source)
		ELSE 'khác' END,
	'untrusted_page', CASE WHEN COALESCE(x.qualify_data->>'pagePath', '') = '' THEN NULL
		WHEN x.qualify_data->>'pagePath' = '/' THEN '/'
		ELSE COALESCE((SELECT path FROM urls WHERE path = split_part(x.qualify_data->>'pagePath', '?', 1)), 'khác') END)`
