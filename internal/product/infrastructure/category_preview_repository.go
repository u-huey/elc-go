package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"github.com/u-huey/elc-go/internal/product/domain"
)

func (r *PostgresProductRepository) PreviewByCategory(ctx context.Context, filter domain.ProductFilter) ([]domain.CategoryPreview, error) {
	conditions, args := buildFilterConditions(filter, facetExclude{})
	conditions = append(conditions, "p.category_id = cat.id")
	query := fmt.Sprintf(`SELECT preview.*, totals.total
		FROM categories cat
		CROSS JOIN LATERAL (SELECT COUNT(*) AS total %[1]s WHERE %[2]s) totals
		CROSS JOIN LATERAL (SELECT %[3]s %[1]s WHERE %[2]s %[4]s LIMIT $%[5]d) preview
		WHERE cat.deleted_at IS NULL`,
		productJoin, strings.Join(conditions, " AND "), productColumns, sortClause(filter.SortBy), len(args)+1)

	rows, err := r.pool.Query(ctx, query, append(args, filter.Limit)...)
	if err != nil {
		return nil, fmt.Errorf("product repository previewByCategory query: %w", err)
	}
	defer rows.Close()

	var products []*domain.ProductWithRelations
	totals := map[string]int{}
	for rows.Next() {
		var total int
		p, err := scanProductWithRelationsRow(trailingColumn{rows, &total})
		if err != nil {
			return nil, fmt.Errorf("product repository previewByCategory scan: %w", err)
		}
		totals[p.CategoryID()] = total
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("product repository previewByCategory rows: %w", err)
	}
	if err := attachDefaultVariants(ctx, r.pool, products); err != nil {
		return nil, err
	}

	var previews []domain.CategoryPreview
	for _, p := range products {
		if len(previews) == 0 || previews[len(previews)-1].CategoryID != p.CategoryID() {
			previews = append(previews, domain.CategoryPreview{CategoryID: p.CategoryID(), TotalCount: totals[p.CategoryID()]})
		}
		last := &previews[len(previews)-1]
		last.Products = append(last.Products, p)
	}
	return previews, nil
}

type trailingColumn struct {
	row  rowScanner
	last any
}

func (t trailingColumn) Scan(dest ...any) error {
	return t.row.Scan(append(dest, t.last)...)
}
