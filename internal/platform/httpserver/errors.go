package httpserver

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type errorResponse struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Fields  map[string][]string `json:"fields,omitempty"`
}

// logger is set once at startup via SetLogger. It exists only so WriteError
// can log the real error behind a 5xx before responding — every other part
// of the app receives its logger via explicit injection, not this global.
var logger *zap.Logger = zap.NewNop()

func SetLogger(l *zap.Logger) {
	logger = l
}

// WriteError is the single place that turns a Go error into an HTTP response.
// Handlers never set status codes for domain errors themselves — they just
// call this. Anything that isn't an *apperr.AppError is treated as an
// unexpected internal error (client gets a generic 500, no leaked detail).
func WriteError(w http.ResponseWriter, err error) {
	var appErr *apperr.AppError
	if !errors.As(err, &appErr) {
		appErr = apperr.NewInternalError(err)
		// A trigger's own unique_violation (no constraint name) carries a message written for
		// staff, e.g. the one-path-one-content rule (routing 1.8). Real constraints stay the
		// module's job to map.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "" {
			appErr = apperr.NewConflictError(pgErr.Message)
		}
	}

	if appErr.Status >= 500 {
		logger.Error("request failed", zap.Error(appErr.Err), zap.String("message", appErr.Message))
	}

	WriteJSON(w, appErr.Status, errorResponse{
		Code:    appErr.Code,
		Message: readableMessage(appErr),
		Fields:  appErr.Fields,
	})
}

func readableMessage(appErr *apperr.AppError) string {
	if appErr.Message != "validation failed" || len(appErr.Fields) == 0 {
		return appErr.Message
	}
	var messages []string
	for _, field := range slices.Sorted(maps.Keys(appErr.Fields)) {
		messages = append(messages, appErr.Fields[field]...)
	}
	return strings.Join(messages, ". ")
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
