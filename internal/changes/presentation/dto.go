package presentation

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/changes/domain"
)

type changeResponse struct {
	ID              string    `json:"id"`
	EntityType      string    `json:"entity_type"`
	EntityID        string    `json:"entity_id"`
	Action          string    `json:"action"`
	Title           string    `json:"title"`
	Status          string    `json:"status"`
	Version         int       `json:"version"`
	Authors         []string  `json:"authors"`
	RequestedBy     string    `json:"requested_by"`
	RequestedByName string    `json:"requested_by_name"`
	Via             string    `json:"via"`
	DecidedBy       *string   `json:"decided_by"`
	Reason          string    `json:"reason"`
	CanDecide       bool      `json:"can_decide"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type detailResponse struct {
	changeResponse
	Before  json.RawMessage `json:"before"`
	Payload json.RawMessage `json:"payload"`
	Events  []eventResponse `json:"events"`
}

type eventResponse struct {
	Event     string    `json:"event"`
	Actor     string    `json:"actor"`
	ActorName string    `json:"actor_name"`
	Reason    string    `json:"reason"`
	Via       string    `json:"via"`
	At        time.Time `json:"at"`
}

type listResponse struct {
	Items []changeResponse `json:"items"`
	Total int              `json:"total"`
}

type decisionRequest struct {
	Version int    `json:"version"`
	Reason  string `json:"reason"`
}

type editRequest struct {
	Version int             `json:"version"`
	Payload json.RawMessage `json:"payload"`
}

type SubmittedResponse struct {
	ChangeID string `json:"change_id"`
	EntityID string `json:"entity_id"`
}

func toResponse(c *domain.Change, viewer string, approver bool) changeResponse {
	return changeResponse{
		ID: c.ID, EntityType: c.EntityType, EntityID: c.EntityID, Action: string(c.Action), Title: c.Title,
		Status: string(c.Status), Version: c.Version, Authors: c.Authors, RequestedBy: c.RequestedBy,
		RequestedByName: c.RequestedByName, Via: string(c.Via), DecidedBy: c.DecidedBy, Reason: c.Reason,
		CanDecide: approver && c.Status == domain.StatusPending && !c.HasAuthor(viewer),
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}
