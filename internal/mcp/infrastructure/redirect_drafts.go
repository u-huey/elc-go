package infrastructure

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
)

const (
	ReleaseName      = "Nháp chuyển hướng"
	redirectAndDraft = `redirects x FULL JOIN redirect_drafts d ON d.from_path = x.from_path`
	redirectID       = `COALESCE(x.id, md5(d.from_path)::uuid)::text`
	redirectReadAt   = `GREATEST(x.updated_at, d.drafted_at)`
	redirectDraft    = `CASE WHEN d.from_path IS NOT NULL THEN jsonb_build_object('action', d.action, 'to_path', d.to_path,
			'is_active', CASE WHEN d.action = 'upsert' THEN d.is_active END, 'via', d.via,
			'drafted_by', d.drafted_by, 'authors', d.authors || d.drafted_by) END`
	redirectSource = `
		SELECT ` + redirectID + ` AS id, 'redirects' AS tbl, COALESCE(x.from_path, d.from_path) AS name,
			CASE WHEN d.from_path IS NOT NULL THEN 'draft' END AS state, ` + redirectReadAt + ` AS dated,
			concat_ws(' ', x.from_path, d.from_path, x.to_path, d.to_path) AS search,
			jsonb_build_object('to', x.to_path, 'active', x.is_active, 'source', x.source, 'draft', ` + redirectDraft + `) AS extra
		FROM ` + redirectAndDraft
	redirectDetails = `
		SELECT ` + redirectID + ` AS id, ` + nothingElse + `,
			jsonb_build_object('note', CASE WHEN x.id IS NULL THEN d.note ELSE x.note END,
				'updated_at', to_char(` + redirectReadAt + ` AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')) AS details
		FROM ` + redirectAndDraft
	releaseSource = `
		SELECT '` + redirectpresentation.ReleaseID + `' AS id, 'redirect_drafts' AS tbl, '` + ReleaseName + `' AS name, NULL::text AS state,
			max(d.drafted_at) AS dated, '` + ReleaseName + `' AS search, jsonb_build_object('total', count(*)) AS extra
		FROM redirect_drafts d`
)

type DraftRow struct {
	ID    string
	Draft map[string]any
}

func RedirectDrafts(ctx context.Context, q db.Querier, caller string) (map[string]DraftRow, error) {
	rows, err := q.Query(ctx, `SELECT m.name, m.id, m.extra->'draft' FROM (`+redirectSource+`) m WHERE m.state = 'draft'`)
	if err != nil {
		return nil, err
	}
	drafts := map[string]DraftRow{}
	shown := []map[string]any{}
	var path string
	var row DraftRow
	_, err = pgx.ForEachRow(rows, []any{&path, &row.ID, &row.Draft}, func() error {
		drafts[path] = row
		shown = append(shown, map[string]any{"draft": row.Draft})
		row.Draft = nil
		return nil
	})
	if err != nil {
		return nil, err
	}
	return drafts, nameDrafters(ctx, q, caller, shown)
}

func nameDrafters(ctx context.Context, q db.Querier, caller string, items []map[string]any) error {
	var drafts []map[string]any
	var ids []string
	for _, item := range items {
		if draft, ok := item["draft"].(map[string]any); ok {
			drafts = append(drafts, draft)
			ids = append(ids, draft["drafted_by"].(string))
		}
	}
	if len(drafts) == 0 {
		return nil
	}
	staff, err := StaffByID(ctx, q, ids)
	if err != nil {
		return err
	}
	for i, draft := range drafts {
		authors, _ := draft["authors"].([]any)
		draft["by"] = domain.MaskEmails(staff[ids[i]].Name)
		draft["mine"] = !slices.ContainsFunc(authors, func(author any) bool { return author != caller })
		delete(draft, "drafted_by")
		delete(draft, "authors")
	}
	return nil
}

func OtherUnicodeForm(ctx context.Context, q db.Querier, paths []string) (found string, err error) {
	err = q.QueryRow(ctx, `SELECT k.path FROM (
			SELECT path FROM urls UNION ALL SELECT from_path FROM redirects UNION ALL SELECT from_path FROM redirect_drafts) k
		JOIN unnest($1::text[]) AS asked(path) ON normalize(k.path, NFC) = normalize(asked.path, NFC) AND k.path <> asked.path
		LIMIT 1`, paths).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return found, err
}
