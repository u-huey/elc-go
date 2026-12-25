package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func writeErr(err error) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	WriteError(w, err)
	return w
}

// Routing 1.8: the database refuses a second content row on a path (unique_violation raised by
// a trigger, so it names no constraint). Whatever route wrote it, the client gets 409 and the message.
func TestWriteErrorMapsTriggerUniqueViolationTo409(t *testing.T) {
	msg := `Đường dẫn "/san-pham/a" đang thuộc về nhiều nội dung cùng lúc`
	w := writeErr(fmt.Errorf("create: %w", &pgconn.PgError{Code: "23505", Message: msg}))
	if w.Code != 409 {
		t.Fatalf("status %d, want 409", w.Code)
	}
	var body struct{ Message string }
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Message != msg {
		t.Errorf("message %q, want %q", body.Message, msg)
	}
}

// A real unique constraint is the module's business: unmapped it stays an internal error.
func TestWriteErrorLeavesNamedConstraintsAlone(t *testing.T) {
	w := writeErr(&pgconn.PgError{Code: "23505", ConstraintName: "users_email_key", Message: "duplicate key"})
	if w.Code != 500 {
		t.Fatalf("status %d, want 500", w.Code)
	}
}

func TestWriteErrorNamesTheInvalidFields(t *testing.T) {
	for _, tc := range []struct{ message, want string }{
		{"validation failed", "Mô tả quá dài. Tiêu đề quá dài"},
		{"thông báo riêng", "thông báo riêng"},
	} {
		w := writeErr(apperr.NewValidationError(tc.message, map[string][]string{"metaTitle": {"Tiêu đề quá dài"}, "metaDescription": {"Mô tả quá dài"}}))
		var body struct{ Message string }
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body.Message != tc.want {
			t.Errorf("message %q, want %q", body.Message, tc.want)
		}
	}
}

func TestWriteErrorMapsMalformedValueTo400(t *testing.T) {
	w := writeErr(fmt.Errorf("get: %w", &pgconn.PgError{Code: "22P02", Message: `invalid input syntax for type uuid: "abc"`}))
	if w.Code != 400 || strings.Contains(w.Body.String(), "uuid") || !strings.Contains(w.Body.String(), "VALIDATION_ERROR") {
		t.Fatalf("want a 400 that does not echo the database message, got %d %s", w.Code, w.Body.String())
	}
}
