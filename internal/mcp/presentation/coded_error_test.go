package presentation

import (
	"errors"
	"testing"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func TestCodedErrorNamesCodeAndFields(t *testing.T) {
	err := error(codedError{apperr.NewValidationError("dữ liệu sai", map[string][]string{
		"title": {"quá dài"}, "slug": {"trống", "sai dạng"},
	})})
	if want := "VALIDATION_ERROR: dữ liệu sai; slug: trống, sai dạng; title: quá dài"; err.Error() != want {
		t.Errorf("text = %q, want %q", err, want)
	}
	var appErr *apperr.AppError
	if !errors.As(err, &appErr) || appErr.Code != "VALIDATION_ERROR" {
		t.Error("the audit log cannot read the code")
	}
}
