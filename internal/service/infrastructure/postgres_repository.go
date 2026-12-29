package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/media"
	"github.com/u-huey/elc-go/internal/service/domain"
)

type PostgresServiceRepository struct {
	pool db.Querier
}

var _ domain.ServiceRepository = (*PostgresServiceRepository)(nil)

func NewPostgresServiceRepository(pool db.Querier) *PostgresServiceRepository {
	return &PostgresServiceRepository{pool: pool}
}

const serviceColumns = `s.id, s.title, s.title_align, s.slug, s.labels,
	s.line, s.brief_prompts, s.brief_fields,
	s.description, s.content, s.images, s.meta_title, s.meta_description,
	s.is_published, s.order_index,
	s.created_at, s.updated_at, s.deleted_at, s.short_title, s.topic_labels,
	ARRAY(SELECT sc.category_id::text FROM service_categories sc WHERE sc.service_id = s.id ORDER BY sc.category_id)`

// selectWithRelations is the shared SELECT for the read queries.
const selectWithRelations = `
	SELECT ` + serviceColumns + `
	FROM services s`

func (r *PostgresServiceRepository) Count(ctx context.Context, filter domain.ServiceFilter) (int, error) {
	query := "SELECT COUNT(*) FROM services s"
	conditions, args := buildFilterConditions(filter)
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var count int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("service repository count: %w", err)
	}
	return count, nil
}

func (r *PostgresServiceRepository) GetAll(ctx context.Context, filter domain.ServiceFilter) ([]*domain.ServiceWithRelations, error) {
	query := selectWithRelations
	conditions, args := buildFilterConditions(filter)
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY s.order_index ASC, s.created_at DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("service repository getAll: %w", err)
	}
	defer rows.Close()

	var services []*domain.ServiceWithRelations
	for rows.Next() {
		s, err := scanServiceWithRelations(rows)
		if err != nil {
			return nil, fmt.Errorf("service repository getAll scan: %w", err)
		}
		services = append(services, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("service repository getAll rows: %w", err)
	}

	return services, nil
}

func (r *PostgresServiceRepository) GetByID(ctx context.Context, id string) (*domain.ServiceWithRelations, error) {
	query := selectWithRelations + " WHERE s.id = $1 AND s.deleted_at IS NULL"

	row := r.pool.QueryRow(ctx, query, id)
	s, err := scanServiceWithRelations(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("service repository getById: %w", err)
	}
	return s, nil
}

func (r *PostgresServiceRepository) GetBySlug(ctx context.Context, slug string) (*domain.ServiceWithRelations, error) {
	query := selectWithRelations + " WHERE s.slug = $1 AND s.deleted_at IS NULL"

	row := r.pool.QueryRow(ctx, query, slug)
	s, err := scanServiceWithRelations(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("service repository getBySlug: %w", err)
	}
	return s, nil
}

func (r *PostgresServiceRepository) Create(ctx context.Context, service *domain.Service) (*domain.Service, error) {
	query := `
		INSERT INTO services (
			title, title_align, slug, labels, line, brief_prompts, description, content, images,
			meta_title, meta_description, is_published, order_index, brief_fields, id, short_title, topic_labels
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, COALESCE(NULLIF($15, '')::uuid, gen_random_uuid()), $16, $17)
		RETURNING id, title, title_align, slug, labels, line, brief_prompts, brief_fields, description, content, images,
			meta_title, meta_description, is_published, order_index, created_at, updated_at, deleted_at, short_title, topic_labels`

	imagesJSON, err := media.MarshalImages(service.Images())
	if err != nil {
		return nil, fmt.Errorf("service repository create (marshal images): %w", err)
	}
	briefFieldsJSON, err := marshalBriefFields(service.BriefFields())
	if err != nil {
		return nil, fmt.Errorf("service repository create (marshal brief fields): %w", err)
	}

	row := r.pool.QueryRow(ctx, query,
		service.Title(), service.TitleAlign(), service.Slug(),
		service.Labels(), service.Line(), service.BriefPrompts(),
		service.Description(), service.Content(), imagesJSON,
		service.MetaTitle(), service.MetaDescription(), service.IsPublished(), service.OrderIndex(),
		briefFieldsJSON, service.ID(), service.ShortTitle(), service.TopicLabels(),
	)
	created, err := scanService(row)
	if err != nil {
		return nil, fmt.Errorf("service repository create: %w", err)
	}
	return created, nil
}

func (r *PostgresServiceRepository) Update(ctx context.Context, service *domain.Service) (*domain.Service, error) {
	query := `
		UPDATE services
		SET title = $1, title_align = $2, slug = $3, labels = $4,
			line = $5, brief_prompts = $6, description = $7, content = $8, images = $9,
			meta_title = $10, meta_description = $11, is_published = $12, order_index = $13, updated_at = $14,
			brief_fields = $16, short_title = $17, topic_labels = $18
		WHERE id = $15
		RETURNING id, title, title_align, slug, labels, line, brief_prompts, brief_fields, description, content, images,
			meta_title, meta_description, is_published, order_index, created_at, updated_at, deleted_at, short_title, topic_labels`

	imagesJSON, err := media.MarshalImages(service.Images())
	if err != nil {
		return nil, fmt.Errorf("service repository update (marshal images): %w", err)
	}
	briefFieldsJSON, err := marshalBriefFields(service.BriefFields())
	if err != nil {
		return nil, fmt.Errorf("service repository update (marshal brief fields): %w", err)
	}

	row := r.pool.QueryRow(ctx, query,
		service.Title(), service.TitleAlign(), service.Slug(),
		service.Labels(), service.Line(), service.BriefPrompts(),
		service.Description(), service.Content(), imagesJSON,
		service.MetaTitle(), service.MetaDescription(), service.IsPublished(), service.OrderIndex(),
		service.UpdatedAt(), service.ID(), briefFieldsJSON, service.ShortTitle(), service.TopicLabels(),
	)
	updated, err := scanService(row)
	if err != nil {
		return nil, fmt.Errorf("service repository update: %w", err)
	}
	return updated, nil
}

func (r *PostgresServiceRepository) SoftDelete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE services SET deleted_at = $1, updated_at = $1 WHERE id = $2",
		time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("service repository softDelete: %w", err)
	}
	return nil
}

func (r *PostgresServiceRepository) Restore(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE services SET deleted_at = NULL, updated_at = $1 WHERE id = $2",
		time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("service repository restore: %w", err)
	}
	return nil
}

func (r *PostgresServiceRepository) Lock(ctx context.Context, id string) (*domain.ServiceWithRelations, error) {
	found, err := scanServiceWithRelations(r.pool.QueryRow(ctx, selectWithRelations+" WHERE s.id = $1 FOR UPDATE OF s", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("service repository lock: %w", err)
	}
	return found, nil
}

func buildFilterConditions(filter domain.ServiceFilter) ([]string, []any) {
	conditions := []string{}
	args := []any{}
	argN := 1

	if !filter.IncludeDeleted {
		conditions = append(conditions, "s.deleted_at IS NULL")
	}
	if filter.IsPublished != nil {
		conditions = append(conditions, fmt.Sprintf("s.is_published = $%d", argN))
		args = append(args, *filter.IsPublished)
		argN++
	}
	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("s.title ILIKE $%d", argN))
		args = append(args, "%"+filter.Search+"%")
		argN++
	}

	return conditions, args
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanService(row rowScanner) (*domain.Service, error) {
	var (
		id, title, titleAlign, slug string
		description                 *string
		metaTitle, metaDescription  *string
		labels, briefPrompts        []string
		line                        string
		content                     json.RawMessage
		imagesRaw                   []byte
		briefFieldsRaw              []byte
		isPublished                 bool
		orderIndex                  int
		createdAt, updatedAt        time.Time
		deletedAt                   *time.Time
		shortTitle                  *string
		topicLabels                 []string
	)

	if err := row.Scan(
		&id, &title, &titleAlign, &slug, &labels,
		&line, &briefPrompts, &briefFieldsRaw,
		&description, &content, &imagesRaw, &metaTitle, &metaDescription,
		&isPublished, &orderIndex,
		&createdAt, &updatedAt, &deletedAt, &shortTitle, &topicLabels,
	); err != nil {
		return nil, err
	}

	images, err := media.UnmarshalImages(imagesRaw)
	if err != nil {
		return nil, fmt.Errorf("scan service (unmarshal images): %w", err)
	}
	briefFields, err := unmarshalBriefFields(briefFieldsRaw)
	if err != nil {
		return nil, fmt.Errorf("scan service (unmarshal brief fields): %w", err)
	}

	service := domain.RehydrateService(
		id, title, titleAlign, slug, labels, line, briefPrompts, briefFields, description, content,
		images, metaTitle, metaDescription, isPublished, orderIndex,
		createdAt, updatedAt, deletedAt,
	)
	service.SetTopicLabels(topicLabels)
	if err := service.SetShortTitle(shortTitle); err != nil {
		return nil, fmt.Errorf("scan service: %w", err)
	}
	return service, nil
}

func scanServiceWithRelations(row rowScanner) (*domain.ServiceWithRelations, error) {
	var (
		id, title, titleAlign, slug string
		description                 *string
		metaTitle, metaDescription  *string
		labels, briefPrompts        []string
		line                        string
		content                     json.RawMessage
		imagesRaw                   []byte
		briefFieldsRaw              []byte
		isPublished                 bool
		orderIndex                  int
		createdAt, updatedAt        time.Time
		deletedAt                   *time.Time
		shortTitle                  *string
		topicLabels                 []string
		categoryIDs                 []string
	)

	if err := row.Scan(
		&id, &title, &titleAlign, &slug, &labels,
		&line, &briefPrompts, &briefFieldsRaw,
		&description, &content, &imagesRaw, &metaTitle, &metaDescription,
		&isPublished, &orderIndex,
		&createdAt, &updatedAt, &deletedAt, &shortTitle, &topicLabels,
		&categoryIDs,
	); err != nil {
		return nil, err
	}

	images, err := media.UnmarshalImages(imagesRaw)
	if err != nil {
		return nil, fmt.Errorf("scan service with relations (unmarshal images): %w", err)
	}
	briefFields, err := unmarshalBriefFields(briefFieldsRaw)
	if err != nil {
		return nil, fmt.Errorf("scan service with relations (unmarshal brief fields): %w", err)
	}

	service := domain.RehydrateService(
		id, title, titleAlign, slug, labels, line, briefPrompts, briefFields, description, content,
		images, metaTitle, metaDescription, isPublished, orderIndex,
		createdAt, updatedAt, deletedAt,
	)

	service.SetTopicLabels(topicLabels)
	if err := service.SetShortTitle(shortTitle); err != nil {
		return nil, fmt.Errorf("scan service with relations: %w", err)
	}

	result := &domain.ServiceWithRelations{Service: service, CategoryIDs: categoryIDs}

	return result, nil
}

// SetCategories replaces the service's category links in one transaction.
func (r *PostgresServiceRepository) SetCategories(ctx context.Context, serviceID string, categoryIDs []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("service repository setCategories begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, "DELETE FROM service_categories WHERE service_id = $1", serviceID); err != nil {
		return fmt.Errorf("service repository setCategories delete: %w", err)
	}
	for _, categoryID := range categoryIDs {
		if _, err := tx.Exec(ctx,
			"INSERT INTO service_categories (service_id, category_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
			serviceID, categoryID,
		); err != nil {
			return fmt.Errorf("service repository setCategories insert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("service repository setCategories commit: %w", err)
	}
	return nil
}

// json.RawMessage, not []byte: pgx sends a []byte parameter as bytea, which a jsonb
// column rejects (media.MarshalImages returns RawMessage for the same reason).
func marshalBriefFields(fields []domain.BriefField) (json.RawMessage, error) {
	if fields == nil {
		fields = []domain.BriefField{}
	}
	return json.Marshal(fields)
}

func unmarshalBriefFields(raw []byte) ([]domain.BriefField, error) {
	fields := []domain.BriefField{}
	if len(raw) == 0 {
		return fields, nil
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		fields = []domain.BriefField{}
	}
	return fields, nil
}
