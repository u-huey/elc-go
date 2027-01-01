package presentation

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type Handler struct {
	svc *application.Service
}

func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

func RegisterRoutes(r chi.Router, h *Handler, verifier httpserver.TokenVerifier) {
	r.Route("/changes", func(r chi.Router) {
		r.Use(httpserver.RequireAuth(verifier))
		r.Use(httpserver.RequirePermission(authdomain.CanWriteContent))
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Put("/{id}", h.Edit)
		r.Post("/{id}/approve", h.Approve)
		r.Post("/{id}/reject", h.Reject)
		r.Post("/{id}/withdraw", h.Withdraw)
	})
}

func Submit(w http.ResponseWriter, r *http.Request, svc *application.Service, entityType string, action domain.Action, entityID string, payload any) {
	var raw json.RawMessage
	if payload != nil {
		var err error
		if raw, err = json.Marshal(payload); err != nil {
			httpserver.WriteError(w, err)
			return
		}
	}
	if action != domain.ActionCreate && uuid.Validate(entityID) != nil {
		httpserver.WriteError(w, apperr.NewValidationError("id sai định dạng", nil))
		return
	}
	actor, _ := httpserver.UserIDFromContext(r.Context())
	c, err := svc.Submit(r.Context(), application.SubmitInput{EntityType: entityType, EntityID: entityID, Action: action, Payload: raw, Actor: actor})
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusAccepted, SubmittedResponse{ChangeID: c.ID, EntityID: c.EntityID})
}

func SubmitBody(w http.ResponseWriter, r *http.Request, svc *application.Service, entityType string, action domain.Action, entityID string) {
	var body json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	Submit(w, r, svc, entityType, action, entityID, body)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	actor, _ := httpserver.UserIDFromContext(r.Context())
	query := r.URL.Query()
	limit, offset, err := httpserver.ParsePagination(r)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if limit == 0 {
		limit = defaultLimit
	}
	f := domain.Filter{
		Status: domain.Status(query.Get("status")), EntityType: query.Get("entity_type"), EntityID: query.Get("entity_id"),
		Limit: min(limit, maxLimit), Offset: offset,
	}
	if query.Get("mine") == "true" {
		f.Author = actor
	}
	list, total, err := h.svc.List(r.Context(), actor, f)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	approver, err := h.svc.IsApprover(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	items := make([]changeResponse, len(list))
	for i, c := range list {
		items[i] = toResponse(c, actor, approver)
	}
	httpserver.WriteJSON(w, http.StatusOK, listResponse{Items: items, Total: total})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := changeID(w, r)
	if !ok {
		return
	}
	actor, _ := httpserver.UserIDFromContext(r.Context())
	d, err := h.svc.Get(r.Context(), id, actor)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	approver, err := h.svc.IsApprover(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	events := make([]eventResponse, len(d.Events))
	for i, e := range d.Events {
		events[i] = eventResponse{Event: e.Name, Actor: e.Actor, ActorName: e.ActorName, Reason: e.Reason, Via: string(e.Via), At: e.At}
	}
	httpserver.WriteJSON(w, http.StatusOK, detailResponse{
		changeResponse: toResponse(d.Change, actor, approver),
		Before:         d.Change.Before, Payload: d.Change.Payload, Events: events,
	})
}

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	decide(h, w, r, func(ctx context.Context, id, actor string, req editRequest) (*domain.Change, error) {
		return h.svc.Edit(ctx, id, actor, req.Version, req.Payload)
	})
}

func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	decide(h, w, r, func(ctx context.Context, id, actor string, req decisionRequest) (*domain.Change, error) {
		return h.svc.Approve(ctx, id, actor, req.Version)
	})
}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	decide(h, w, r, func(ctx context.Context, id, actor string, req decisionRequest) (*domain.Change, error) {
		return h.svc.Reject(ctx, id, actor, req.Version, req.Reason)
	})
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	id, ok := changeID(w, r)
	if !ok {
		return
	}
	actor, _ := httpserver.UserIDFromContext(r.Context())
	c, err := h.svc.Withdraw(r.Context(), id, actor, 0, domain.ViaAdmin)
	h.write(w, r, c, err)
}

func decide[T any](h *Handler, w http.ResponseWriter, r *http.Request, run func(context.Context, string, string, T) (*domain.Change, error)) {
	id, ok := changeID(w, r)
	if !ok {
		return
	}
	var req T
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	actor, _ := httpserver.UserIDFromContext(r.Context())
	c, err := run(r.Context(), id, actor, req)
	h.write(w, r, c, err)
}

func changeID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("yêu cầu"))
		return "", false
	}
	return id, true
}

func (h *Handler) write(w http.ResponseWriter, r *http.Request, c *domain.Change, err error) {
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	actor, _ := httpserver.UserIDFromContext(r.Context())
	httpserver.WriteJSON(w, http.StatusOK, toResponse(c, actor, false))
}
