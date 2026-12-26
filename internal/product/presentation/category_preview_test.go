package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/product/domain"
)

type previewRepo struct {
	stubRepo
	sections []domain.CategoryPreview
}

func (s *previewRepo) PreviewByCategory(_ context.Context, f domain.ProductFilter) ([]domain.CategoryPreview, error) {
	s.lastFilter = f
	return s.sections, nil
}

func previewRequest(t *testing.T, repo domain.ProductRepository, query string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	RegisterRoutes(router, NewProductHandler(repo, nil), fakeVerifier{})
	req := httptest.NewRequest(http.MethodGet, "/products/preview/by-category"+query, nil)
	req.Header.Set("Authorization", "Bearer admin")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPreviewByCategoryIsAlwaysPublicAndBounded(t *testing.T) {
	for query, limit := range map[string]int{"": 5, "?limit=3&status=draft&include_deleted=true": 3, "?limit=999": 24} {
		repo := &previewRepo{sections: []domain.CategoryPreview{{CategoryID: "c1", TotalCount: 7}}}
		rec := previewRequest(t, repo, query)
		if rec.Code != http.StatusOK {
			t.Fatalf("%q: status %d", query, rec.Code)
		}
		f := repo.lastFilter
		if f.Limit != limit || f.IncludeDeleted || f.Status == nil || *f.Status != domain.ProductStatusPublished {
			t.Fatalf("%q: filter %+v", query, f)
		}
		var body struct {
			Data []struct {
				CategoryID string            `json:"category_id"`
				TotalCount int               `json:"total_count"`
				Products   []json.RawMessage `json:"products"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Data) != 1 || body.Data[0].CategoryID != "c1" || body.Data[0].TotalCount != 7 || body.Data[0].Products == nil {
			t.Fatalf("%q: body %s", query, rec.Body.String())
		}
	}
}

func TestPreviewByCategoryRejectsBadLimit(t *testing.T) {
	if rec := previewRequest(t, &previewRepo{}, "?limit=0"); rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rec.Code)
	}
}
