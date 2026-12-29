package topiclabel

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

func RegisterRoutes(r chi.Router, q db.Querier) {
	r.Get("/topic-labels", func(w http.ResponseWriter, req *http.Request) {
		options, err := Options(req.Context(), q)
		if err != nil {
			httpserver.WriteError(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusOK, options)
	})
}
