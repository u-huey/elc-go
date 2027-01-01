package application

import (
	"context"
	"encoding/json"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

const maxDraftsShown = 100

func OpenRelease(ctx context.Context, service *changesapplication.Service, q db.Querier, caller string) (map[string]any, error) {
	current, err := service.Current(ctx, redirect.ReleaseEntity, redirect.ReleaseID)
	if err != nil {
		return nil, err
	}
	var release struct {
		Drafts []map[string]any `json:"drafts"`
	}
	if err := json.Unmarshal(current.Data, &release); err != nil {
		return nil, err
	}
	known, err := infrastructure.RedirectDrafts(ctx, q, caller)
	if err != nil {
		return nil, err
	}
	total := len(release.Drafts)
	shown := make([]any, 0, min(total, maxDraftsShown))
	for _, row := range release.Drafts[:min(total, maxDraftsShown)] {
		path, _ := row["from_path"].(string)
		extra := known[path]
		delete(row, "drafted_by")
		if row["action"] == "delete" {
			delete(row, "is_active")
		}
		row["id"], row["via"], row["by"], row["mine"] = extra.ID, extra.Draft["via"], extra.Draft["by"], extra.Draft["mine"]
		shown = append(shown, row)
	}
	item := domain.Outgoing(map[string]any{"id": redirect.ReleaseID, "name": infrastructure.ReleaseName, "total": total, "drafts": shown})
	if total > maxDraftsShown {
		return item, nil
	}
	item["draft_digest"], err = changes.Digest(current.Data)
	return item, err
}
