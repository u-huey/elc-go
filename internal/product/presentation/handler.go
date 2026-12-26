package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
	"github.com/u-huey/elc-go/internal/product/application"
	"github.com/u-huey/elc-go/internal/product/domain"
)

type ProductHandler struct {
	repo    domain.ProductRepository
	changes *changesapplication.Service
}

func NewProductHandler(repo domain.ProductRepository, changes *changesapplication.Service) *ProductHandler {
	return &ProductHandler{repo: repo, changes: changes}
}

func parseProductFilter(r *http.Request) (domain.ProductFilter, error) {
	q := r.URL.Query()

	filter := domain.ProductFilter{
		IncludeDeleted: q.Get("include_deleted") == "true",
	}

	if v := q.Get("category_id"); v != "" {
		filter.CategoryID = &v
	}
	if v := q.Get("category_ids"); v != "" {
		filter.CategoryIDs = splitNonEmpty(v)
	}
	if v := q.Get("brand_id"); v != "" {
		filter.BrandID = &v
	}
	if v := q.Get("brand_ids"); v != "" {
		filter.BrandIDs = splitNonEmpty(v)
	}
	if v := q.Get("product_line_id"); v != "" {
		filter.ProductLineID = &v
	}

	if v := q.Get("is_featured"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return filter, err
		}
		filter.IsFeatured = &b
	}
	if v := q.Get("status"); v != "" {
		status := domain.ProductStatus(v)
		if !status.IsValid() {
			return filter, apperr.NewValidationError("validation failed", map[string][]string{
				"status": {"invalid status value"},
			})
		}
		filter.Status = &status
	}

	limit, offset, err := httpserver.ParsePagination(r)
	if err != nil {
		return filter, err
	}
	filter.Limit = limit
	filter.Offset = offset

	filter.Search = strings.TrimSpace(q.Get("search"))

	if v := q.Get("min_price"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return filter, err
		}
		filter.MinPrice = &n
	}
	if v := q.Get("max_price"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return filter, err
		}
		filter.MaxPrice = &n
	}

	if v := q.Get("sort_by"); v != "" {
		switch v {
		case domain.SortByPriceAsc, domain.SortByPriceDesc, domain.SortByNewest:
			filter.SortBy = v
		default:
			return filter, apperr.NewValidationError("validation failed", map[string][]string{
				"sort_by": {"invalid sort_by value"},
			})
		}
	}

	// attr_<code>=val1,val2 (discrete facets) / attr_<code>_min /
	// attr_<code>_max (number-range facets) — same comma-joined convention
	// as brand_ids/category_ids above.
	for key, values := range q {
		if len(values) == 0 {
			continue
		}
		code, hasPrefix := strings.CutPrefix(key, "attr_")
		if !hasPrefix || code == "" {
			continue
		}
		switch {
		case strings.HasSuffix(code, "_min"):
			n, err := strconv.ParseFloat(values[0], 64)
			if err != nil {
				return filter, err
			}
			c := strings.TrimSuffix(code, "_min")
			if filter.AttributeRanges == nil {
				filter.AttributeRanges = map[string][2]*float64{}
			}
			bounds := filter.AttributeRanges[c]
			bounds[0] = &n
			filter.AttributeRanges[c] = bounds
		case strings.HasSuffix(code, "_max"):
			n, err := strconv.ParseFloat(values[0], 64)
			if err != nil {
				return filter, err
			}
			c := strings.TrimSuffix(code, "_max")
			if filter.AttributeRanges == nil {
				filter.AttributeRanges = map[string][2]*float64{}
			}
			bounds := filter.AttributeRanges[c]
			bounds[1] = &n
			filter.AttributeRanges[c] = bounds
		default:
			for _, v := range splitNonEmpty(values[0]) {
				filter.AttributeTokens = append(filter.AttributeTokens, code+":"+v)
			}
		}
	}

	return filter, nil
}

// isStaff reports whether the request carries a valid token whose role may
// write content (see httpserver.OptionalAuth on the read routes). Everyone
// else is a visitor.
func isStaff(r *http.Request) bool {
	role, _ := httpserver.RoleFromContext(r.Context())
	return authdomain.CanWriteContent(role)
}

// publicFilter pins a visitor's query to published, non-deleted rows no matter
// what the query string asked for. Because list, count, facets, total and
// search all read the same filter, pinning it here covers all of them.
func publicFilter(filter domain.ProductFilter) domain.ProductFilter {
	published := domain.ProductStatusPublished
	filter.Status = &published
	filter.IncludeDeleted = false
	return filter
}

// visibleTo hides a product from visitors unless it is published: they get
// "not found", never "forbidden", so the product's existence is not revealed.
func visibleTo(r *http.Request, p *domain.ProductWithRelations) bool {
	return p != nil && (isStaff(r) || p.Status() == domain.ProductStatusPublished)
}

func splitNonEmpty(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	return result
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := parseProductFilter(r)
	if err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid query params", nil))
		return
	}

	if !isStaff(r) {
		filter = publicFilter(filter)
	}

	result, err := application.ListProducts(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProductListResponse(result, isStaff(r)))
}

const (
	defaultPreviewLimit = 5
	maxPreviewLimit     = 24
)

func (h *ProductHandler) PreviewByCategory(w http.ResponseWriter, r *http.Request) {
	limit, _, err := httpserver.ParsePagination(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if limit == 0 {
		limit = defaultPreviewLimit
	}
	filter := publicFilter(domain.ProductFilter{Limit: min(limit, maxPreviewLimit)})

	previews, err := application.PreviewProductsByCategory(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toCategoryPreviewListResponse(previews))
}

func (h *ProductHandler) Count(w http.ResponseWriter, r *http.Request) {
	filter, err := parseProductFilter(r)
	if err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid query params", nil))
		return
	}

	if !isStaff(r) {
		filter = publicFilter(filter)
	}

	count, err := application.CountProducts(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	p, err := application.GetProductByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if !visibleTo(r, p) {
		httpserver.WriteError(w, apperr.NewNotFoundError("product"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProductResponse(p, isStaff(r)))
}

func (h *ProductHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	p, err := application.GetProductBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if !visibleTo(r, p) {
		httpserver.WriteError(w, apperr.NewNotFoundError("product"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toProductResponse(p, isStaff(r)))
}

func (h *ProductHandler) GetByIDsBatch(w http.ResponseWriter, r *http.Request) {
	var req byIDsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}

	products, err := application.GetProductsByIDs(r.Context(), h.repo, req.IDs)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	if !isStaff(r) {
		visible := products[:0:0]
		for _, p := range products {
			if visibleTo(r, p) {
				visible = append(visible, p)
			}
		}
		products = visible
	}

	httpserver.WriteJSON(w, http.StatusOK, toProductResponseList(products, isStaff(r)))
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.submitBody(w, r, changes.ActionCreate)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	h.submitBody(w, r, changes.ActionUpdate)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionDelete, nil)
}

func (h *ProductHandler) Restore(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionRestore, nil)
}

func (h *ProductHandler) Archive(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionArchive, nil)
}

func (h *ProductHandler) Unarchive(w http.ResponseWriter, r *http.Request) {
	h.submit(w, r, changes.ActionUnarchive, nil)
}

const maxWriteBodyBytes = 2 << 20

func (h *ProductHandler) submitBody(w http.ResponseWriter, r *http.Request, action changes.Action) {
	var body json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxWriteBodyBytes)).Decode(&body); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submit(w, r, action, body)
}

func (h *ProductHandler) submit(w http.ResponseWriter, r *http.Request, action changes.Action, payload any) {
	changespresentation.Submit(w, r, h.changes, application.ProductEntity, action, chi.URLParam(r, "id"), payload)
}
