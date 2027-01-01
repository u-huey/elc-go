package presentation

import (
	"maps"
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type codedError struct {
	app *apperr.AppError
}

func withCode(err error) error {
	return codedError{safeError(err)}
}

func (e codedError) Error() string {
	text := e.app.Code + ": " + e.app.Message
	for _, field := range slices.Sorted(maps.Keys(e.app.Fields)) {
		text += "; " + field + ": " + strings.Join(e.app.Fields[field], ", ")
	}
	return text
}

func (e codedError) Unwrap() error {
	return e.app
}
