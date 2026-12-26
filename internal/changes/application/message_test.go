package application

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func TestApplyError_HidesDatabaseDetails(t *testing.T) {
	pg := func(code, table, constraint, message string) error {
		return &pgconn.PgError{Code: code, TableName: table, ConstraintName: constraint, Message: message}
	}
	raw := `duplicate key value violates unique constraint "x"`
	for _, c := range []struct {
		err  error
		want string
	}{
		{pg("23505", "branches", "branches_slug_unique_active", raw), "đường dẫn (slug) đã được dùng"},
		{pg("23505", "brands", "brands_name_key", raw), "tên đã được dùng"},
		{pg("23505", "products", "products_sku_key", raw), "mã đã được dùng"},
		{pg("23505", "product_lines", "product_lines_brand_code_unique_active", raw), "mã đã được dùng"},
		{pg("23505", "redirects", "redirects_from_path_key", raw), "dữ liệu bị trùng với nội dung đã có"},
		{pg("23503", "news", "news_category_id_fkey", raw), "nội dung liên quan không còn tồn tại"},
		{pg("23502", "branches", "", `null value in column "description"`), "dữ liệu thiếu hoặc không hợp lệ"},
		{pg("23514", "news", "news_title_align_check", raw), "dữ liệu thiếu hoặc không hợp lệ"},
		{pg("23505", "", "", `Đường dẫn "/a" đang thuộc về nhiều nội dung cùng lúc`), `Đường dẫn "/a" đang thuộc về nhiều nội dung cùng lúc`},
	} {
		var got *apperr.AppError
		if !errors.As(applyError(c.err), &got) || got.Status != 409 || got.Message != c.want {
			t.Errorf("%v: got %v", c.err, got)
		}
	}
}
