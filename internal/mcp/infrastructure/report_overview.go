package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

const overviewQuery = `
	SELECT jsonb_object_agg(type, counts) FROM (
		SELECT 'news' AS type, jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS NOT FALSE),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS FALSE),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) AS counts FROM news
		UNION ALL SELECT 'page', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS NOT FALSE),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS FALSE),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM pages
		UNION ALL SELECT 'service', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS NOT FALSE),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS FALSE),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM services
		UNION ALL SELECT 'project', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS NOT FALSE),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS FALSE),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM projects
		UNION ALL SELECT 'branch', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS NOT FALSE),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND is_published IS FALSE),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM branches
		UNION ALL SELECT 'product', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL AND status = 'published'),
			'draft', count(*) FILTER (WHERE deleted_at IS NULL AND status = 'draft'),
			'proposed', count(*) FILTER (WHERE deleted_at IS NULL AND status = 'proposed'),
			'archived', count(*) FILTER (WHERE deleted_at IS NULL AND status = 'archived'),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM products
		UNION ALL SELECT 'product_line', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM product_lines
		UNION ALL SELECT 'brand', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM brands
		UNION ALL SELECT 'category', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM categories
		UNION ALL SELECT 'group', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM group_categories
		UNION ALL SELECT 'hp_page', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM hp_pages
		UNION ALL SELECT 'project_type', jsonb_build_object(
			'published', count(*) FILTER (WHERE deleted_at IS NULL),
			'deleted', count(*) FILTER (WHERE deleted_at IS NOT NULL)) FROM project_type
		UNION ALL SELECT 'faq', jsonb_build_object(
			'published', count(*) FILTER (WHERE is_published),
			'draft', count(*) FILTER (WHERE NOT is_published)) FROM faqs
		UNION ALL SELECT 'review', jsonb_build_object(
			'published', count(*) FILTER (WHERE is_published),
			'draft', count(*) FILTER (WHERE NOT is_published)) FROM reviews
		UNION ALL SELECT 'contact', jsonb_build_object(
			'published', count(*) FILTER (WHERE is_active IS NOT FALSE),
			'draft', count(*) FILTER (WHERE is_active IS FALSE)) FROM contacts
		UNION ALL SELECT 'redirect', jsonb_build_object(
			'published', count(*) FILTER (WHERE is_active),
			'draft', count(*) FILTER (WHERE NOT is_active)) FROM redirects
	) AS content`

func ContentOverview(ctx context.Context, pool *pgxpool.Pool) (map[string]map[string]int, error) {
	var content map[string]map[string]int
	err := pool.QueryRow(ctx, overviewQuery).Scan(&content)
	return content, err
}
