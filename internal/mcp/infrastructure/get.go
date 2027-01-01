package infrastructure

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

func Get(ctx context.Context, pool *pgxpool.Pool, caller string, filter domain.GetFilter) (domain.Opened, error) {
	source := findSources[filter.Type]
	rows, err := pool.Query(ctx, `
		SELECT m.id, CASE WHEN 'body' = ANY ($3::text[]) THEN d.body END,
			`+itemFields+` || d.details || jsonb_build_object(
				'faq_ids', (SELECT jsonb_agg(x.id ORDER BY `+faqOrder+`) FROM faqs x WHERE x.owner_id::text = m.id),
				'faqs', CASE WHEN 'faqs' = ANY ($3) THEN `+ownedFAQs+` END,
				'seo', CASE WHEN 'seo' = ANY ($3) THEN d.seo END,
				'images', CASE WHEN 'images' = ANY ($3) THEN d.images END,
				'variants', CASE WHEN 'variants' = ANY ($3) THEN d.variants END)
		FROM (`+source.sql+`) m JOIN (`+getSources[filter.Type]+`) d ON d.id = m.id
		WHERE m.id = ANY ($2::text[])
		ORDER BY array_position($2, m.id)`, source.dateField, filter.IDs, filter.Include)
	if err != nil {
		return domain.Opened{}, err
	}
	opened := domain.Opened{Items: []map[string]any{}, NotFound: slices.Clone(filter.IDs)}
	var budget domain.BodyBudget
	var id string
	var body []byte
	var fields map[string]any
	_, err = pgx.ForEachRow(rows, []any{&id, &body, &fields}, func() error {
		item := domain.Outgoing(fields)
		if blocks := domain.ArticleBlocks(body); body != nil && len(blocks) > 0 {
			if budget.Take(blocks) {
				item["body"] = blocks
			} else {
				item["body_omitted"] = domain.BodyOmittedMsg
			}
		}
		opened.Items = append(opened.Items, item)
		opened.NotFound = slices.DeleteFunc(opened.NotFound, func(asked string) bool { return asked == id })
		fields = nil
		return nil
	})
	if err != nil {
		return opened, err
	}
	return opened, nameDrafters(ctx, pool, caller, opened.Items)
}
