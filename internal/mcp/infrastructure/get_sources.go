package infrastructure

import productapplication "github.com/u-huey/elc-go/internal/product/application"

const (
	seoFields = `jsonb_build_object('meta_title', x.meta_title, 'meta_description', x.meta_description)`
	gallery   = `(SELECT jsonb_agg(jsonb_build_object('url', i->'url', 'alt', i->'alt', 'caption', i->'caption', 'role', i->'role'))
		FROM jsonb_path_query(x.images, '$[*]') AS i)`
	cover          = `CASE WHEN COALESCE(x.image_url, '') <> '' THEN jsonb_build_array(jsonb_build_object('url', x.image_url)) END`
	exactUpdatedAt = `to_char(x.updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
	articleFields  = `'updated_at', ` + exactUpdatedAt + `, 'slug', x.slug, 'short_title', x.short_title,
				'title_align', x.title_align, 'is_published', x.is_published, 'order_index', x.order_index`
	catalogFields = `'updated_at', ` + exactUpdatedAt + `, 'slug', x.slug, 'is_featured', x.is_featured, 'order_index', x.order_index`
	faqOrder      = `x.order_index, x.created_at, x.id`
	ownedFAQs     = `(SELECT jsonb_agg(jsonb_build_object('id', x.id, 'question', x.question, 'order_index', x.order_index,
					'is_published', x.is_published, 'updated_at', ` + exactUpdatedAt + `) ORDER BY ` + faqOrder + `)
				FROM faqs x WHERE x.owner_id::text = m.id)`
	nothingElse = `NULL::jsonb AS body, NULL::jsonb AS seo, NULL::jsonb AS images, NULL::jsonb AS variants`
)

var getSources = map[string]string{
	"news": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, ` + gallery + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + articleFields + `, 'title', x.title, 'excerpt', x.excerpt, 'topic_labels', x.topic_labels,
				'category_id', x.category_id, 'category', (SELECT name FROM categories WHERE id = x.category_id)) AS details
		FROM news x`,
	"page": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, NULL::jsonb AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + articleFields + `, 'title', x.title) AS details
		FROM pages x`,
	"service": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, ` + gallery + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + articleFields + `, 'title', x.title, 'description', x.description, 'labels', x.labels,
				'topic_labels', x.topic_labels, 'brief_prompts', x.brief_prompts, 'brief_fields', x.brief_fields,
				'category_ids', (SELECT jsonb_agg(l.category_id ORDER BY l.category_id) FROM service_categories l WHERE l.service_id = x.id),
				'categories', (SELECT jsonb_agg(c.name ORDER BY c.name) FROM service_categories l
					JOIN categories c ON c.id = l.category_id WHERE l.service_id = x.id)) AS details
		FROM services x`,
	"project": `
		SELECT x.id::text AS id, x.description AS body, ` + seoFields + ` AS seo, ` + gallery + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + articleFields + `, 'title', x.title, 'is_featured', x.is_featured, 'topic_labels', x.topic_labels, 'location', x.location,
				'project_type_id', x.project_type_id, 'ward', x.ward, 'completed_at', x.completed_at, 'completed_precision', x.completed_precision,
				'indoor_units', x.indoor_units, 'capacity_hp', x.capacity_hp, 'airflow_m3h', x.airflow_m3h,
				'area_m2', x.area_m2, 'floors', x.floors, 'duration_days', x.duration_days,
				'warranty_months', x.warranty_months, 'brands', x.brands,
				'service_ids', (SELECT jsonb_agg(l.service_id ORDER BY l.service_id) FROM project_service l WHERE l.project_id = x.id),
				'services', (SELECT jsonb_agg(s.title ORDER BY s.title) FROM project_service l
					JOIN services s ON s.id = l.service_id WHERE l.project_id = x.id),
				'categories', (SELECT jsonb_agg(jsonb_build_object('category_id', c.id, 'name', c.name, 'condition', l.condition) ORDER BY c.name)
					FROM project_category l JOIN categories c ON c.id = l.category_id WHERE l.project_id = x.id)) AS details
		FROM projects x`,
	"project_type": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo,
			CASE WHEN COALESCE(x.image, '') <> '' THEN jsonb_build_array(jsonb_build_object('url', x.image)) END AS images,
			NULL::jsonb AS variants,
			jsonb_build_object(` + catalogFields + `, 'image', x.image,
				'category_ids', (SELECT jsonb_agg(l.category_id ORDER BY l.category_id) FROM project_type_category l WHERE l.project_type_id = x.id),
				'categories', (SELECT jsonb_agg(c.name ORDER BY c.name) FROM project_type_category l
				JOIN categories c ON c.id = l.category_id WHERE l.project_type_id = x.id)) AS details
		FROM project_type x`,
	"product": `
		SELECT x.id::text AS id, x.description AS body, ` + seoFields + ` AS seo, ` + gallery + ` AS images, ` + productVariants + ` AS variants,
			jsonb_build_object(` + catalogFields + `, 'name_align', x.name_align, 'category_id', x.category_id, 'brand_id', x.brand_id,
				'highlights', x.highlights, 'topic_labels', x.topic_labels, 'product_line_id', x.product_line_id,
				'product_line', (SELECT name FROM product_lines WHERE id = x.product_line_id),
				'options', (SELECT jsonb_agg(jsonb_build_object('name', o.name,
						'values', (SELECT jsonb_agg(ov.value ORDER BY ov.order_index, ov.id) FROM product_option_values ov WHERE ov.option_id = o.id))
						ORDER BY o.order_index, o.id) FROM product_options o WHERE o.product_id = x.id),
				'attribute_values', (SELECT jsonb_agg(jsonb_build_object('attribute_definition_id', a.id, 'name', a.name, 'unit', a.unit,
						'data_type', a.data_type, 'value_number', v.value_number, 'value_boolean', v.value_boolean,
						'value_text', v.value_text, 'value_options', v.value_options) ORDER BY a.order_index, a.name)
					FROM product_attribute_values v JOIN attribute_definitions a ON a.id = v.attribute_definition_id
					WHERE v.product_id = x.id AND v.deleted_at IS NULL AND a.deleted_at IS NULL)) AS details
		FROM products x`,
	"product_line": `
		SELECT x.id::text AS id, ` + nothingElse + `,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'brand_id', x.brand_id, 'category_id', x.category_id,
				'tier_rank', x.tier_rank, 'description', x.description, 'mpn_prefixes', x.mpn_prefixes,
				'category', (SELECT name FROM categories WHERE id = x.category_id)) AS details
		FROM product_lines x`,
	"brand": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo,
			CASE WHEN x.logo_url <> '' THEN jsonb_build_array(jsonb_build_object('url', x.logo_url)) END AS images,
			NULL::jsonb AS variants, jsonb_build_object(` + catalogFields + `, 'logo_url', x.logo_url, 'warranty_policy', x.warranty_policy) AS details
		FROM brands x`,
	"category": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, ` + cover + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + catalogFields + `, 'group_id', x.group_id, 'image_url', x.image_url, 'is_hidden', x.is_hidden,
				'attributes', (SELECT jsonb_agg(a.code ORDER BY a.order_index, a.code)
				FROM category_attribute_definitions l JOIN attribute_definitions a ON a.id = l.attribute_definition_id
				WHERE l.category_id = x.id AND a.deleted_at IS NULL)) AS details
		FROM categories x`,
	"group": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, ` + cover + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object(` + catalogFields + `, 'image_url', x.image_url, 'is_hidden', x.is_hidden,
				'categories', (SELECT jsonb_agg(c.name ORDER BY c.order_index, c.name)
				FROM categories c WHERE c.group_id = x.id AND c.deleted_at IS NULL)) AS details
		FROM group_categories x`,
	"attribute": `
		SELECT x.id::text AS id, ` + nothingElse + `,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'group_label', x.group_label, 'options', x.options,
				'is_required', x.is_required, 'order_index', x.order_index,
				'category_ids', (SELECT jsonb_agg(l.category_id ORDER BY l.category_id) FROM category_attribute_definitions l WHERE l.attribute_definition_id = x.id),
				'categories', (SELECT jsonb_agg(c.name ORDER BY c.name) FROM category_attribute_definitions l
					JOIN categories c ON c.id = l.category_id WHERE l.attribute_definition_id = x.id)) AS details
		FROM attribute_definitions x`,
	"hp_page": `
		SELECT x.id::text AS id, x.content AS body, ` + seoFields + ` AS seo, ` + cover + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'slug', x.slug, 'image_url', x.image_url, 'order_index', x.order_index,
				'attribute_code', x.attribute_code, 'attribute_values', x.attribute_values,
				'category_ids', x.category_ids, 'brand_ids', x.brand_ids,
				'categories', (SELECT jsonb_agg(name ORDER BY name) FROM categories WHERE id = ANY (x.category_ids)),
				'brands', (SELECT jsonb_agg(name ORDER BY name) FROM brands WHERE id = ANY (x.brand_ids))) AS details
		FROM hp_pages x`,
	"catalog_page": `
		SELECT '` + productapplication.CatalogPageID + `' AS id, x.content AS body, ` + seoFields + ` AS seo, NULL::jsonb AS images, NULL::jsonb AS variants,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `) AS details
		FROM product_catalog_page x`,
	"branch": `
		SELECT x.id::text AS id, x.description AS body, ` + seoFields + ` AS seo, ` + gallery + ` AS images, NULL::jsonb AS variants,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'slug', x.slug, 'name_align', x.name_align, 'phone', x.phone, 'email', x.email,
				'maps_url', x.maps_url, 'maps_embed', x.maps_embed, 'province_name', x.province_name, 'ward_name', x.ward_name,
				'postal_code', x.postal_code, 'is_published', x.is_published, 'order_index', x.order_index) AS details
		FROM branches x`,
	"contact": `
		SELECT x.id::text AS id, ` + nothingElse + `,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'type', x.type, 'label', x.label, 'is_active', x.is_active, 'order_index', x.order_index) AS details
		FROM contacts x`,
	"faq": `
		SELECT x.id::text AS id, ` + nothingElse + `,
			jsonb_build_object('updated_at', ` + exactUpdatedAt + `, 'answer', x.answer, 'is_published', x.is_published,
				'order_index', x.order_index) AS details
		FROM faqs x`,
	"review":   `SELECT x.id::text AS id, ` + nothingElse + `, '{}'::jsonb AS details FROM reviews x`,
	"redirect": `SELECT x.id::text AS id, ` + nothingElse + `, jsonb_build_object('note', x.note) AS details FROM redirects x`,
	"url": `
		SELECT x.path AS id, ` + nothingElse + `,
			jsonb_build_object('updated_at', to_char(x.changed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
				'note', x.note, 'keep_gone', x.keep_gone) AS details
		FROM urls x`,
	"lead": `SELECT x.id::text AS id, ` + nothingElse + `, '{}'::jsonb AS details FROM inquiries x`,
}

const productVariants = `(SELECT jsonb_agg(jsonb_build_object(
		'mpn', v.mpn, 'sku', v.sku, 'gtin', v.gtin, 'is_default', v.is_default, 'is_active', v.is_active,
		'is_component_only', NOT v.is_standalone, 'stock_status', v.stock_status, 'original_price', v.original_price, 'sale_price', v.sale_price,
		'discount_percent', v.discount_percent, 'weight', v.weight,
		'option_selections', (SELECT jsonb_agg(jsonb_build_object('option_name', o.name, 'value', ov.value) ORDER BY o.order_index, o.id) FROM product_variant_option_values l
			JOIN product_option_values ov ON ov.id = l.option_value_id JOIN product_options o ON o.id = ov.option_id
			WHERE l.variant_id = v.id),
		'components', (SELECT jsonb_agg(jsonb_build_object('mpn', part.mpn, 'quantity', l.quantity, 'role', l.role) ORDER BY part.mpn)
			FROM product_variant_components l JOIN product_variants part ON part.id = l.component_variant_id
			WHERE l.parent_variant_id = v.id)) ORDER BY v.order_index, v.mpn)
	FROM product_variants v WHERE v.product_id = x.id AND v.deleted_at IS NULL)`
