//go:build integration

package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type racedBrand struct {
	brandModule
	duringDryRun, beforeGuard func()
}

func once(race *func()) {
	if run := *race; run != nil {
		*race = nil
		run()
	}
}

func (m *racedBrand) Snapshot(ctx context.Context, q db.Querier, id string) (*domain.Snapshot, error) {
	snapshot, err := m.brandModule.Snapshot(ctx, q, id)
	if err != nil || snapshot == nil {
		return snapshot, err
	}
	var at time.Time
	if err := q.QueryRow(ctx, "SELECT updated_at FROM brands WHERE id = $1", id).Scan(&at); err != nil {
		return nil, err
	}
	return domain.Encode(snapshot.Title, map[string]any{"name": snapshot.Title, "updated_at": at})
}

func (m *racedBrand) Apply(ctx context.Context, q db.Querier, action domain.Action, id string, payload json.RawMessage) error {
	once(&m.duringDryRun)
	return m.brandModule.Apply(ctx, q, action, id, payload)
}

func (m *racedBrand) Contributors(context.Context, db.Querier, string) ([]string, error) {
	once(&m.beforeGuard)
	return nil, nil
}

func TestGuardedSubmit_Races(t *testing.T) {
	ctx := context.Background()
	e := setup(t)
	module := &racedBrand{}
	e.svc.Register("test_brand", module)
	slug := fmt.Sprintf("it-changes-guard-%d", time.Now().UnixNano())
	var id string
	var readAt time.Time
	if err := e.pool.QueryRow(ctx, "INSERT INTO brands (name, slug) VALUES ('gốc', $1) RETURNING id, updated_at", slug).Scan(&id, &readAt); err != nil {
		t.Fatal(err)
	}
	submit := func(name string, guard *application.Guard) (*domain.Change, error) {
		payload, _ := json.Marshal(map[string]string{"name": name})
		return e.svc.Submit(ctx, application.SubmitInput{
			EntityType: "test_brand", EntityID: id, Action: domain.ActionUpdate, Payload: payload, Actor: e.author, Guard: guard,
		})
	}
	stored := func() (out string) {
		t.Helper()
		if err := e.pool.QueryRow(ctx, `SELECT COALESCE(string_agg(payload->>'name' || ' v' || version, ','), '')
			FROM content_changes WHERE entity_id = $1`, id).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	module.beforeGuard = func() {
		if err := e.pool.QueryRow(ctx, "UPDATE brands SET name = 'sửa thẳng', updated_at = now() WHERE id = $1 RETURNING updated_at", id).Scan(&readAt); err != nil {
			t.Error(err)
		}
	}
	if _, err := submit("từ AI", &application.Guard{ExpectedUpdatedAt: readAt}); code(err) != "BASE_CHANGED" || stored() != "" {
		t.Errorf("base changed after dry run: %v, stored %q", err, stored())
	}

	rival := func(query string) func() {
		return func() {
			if _, err := e.pool.Exec(ctx, query, id, e.author); err != nil {
				t.Error(err)
			}
		}
	}
	module.duringDryRun = rival(`INSERT INTO content_changes (entity_type, entity_id, action, payload, status, version, authors, requested_by)
		VALUES ('test_brand', $1, 'update', '{"name":"trên admin"}', 'pending', 1, ARRAY[$2::uuid], $2)`)
	if _, err := submit("từ AI", &application.Guard{ExpectedUpdatedAt: readAt}); code(err) != "OPEN_EXISTS" || stored() != "trên admin v1" {
		t.Errorf("request opened after dry run: %v, stored %q", err, stored())
	}

	open, err := e.svc.Open(ctx, "test_brand", id)
	if err != nil || open == nil {
		t.Fatalf("open: %v %+v", err, open)
	}
	module.duringDryRun = rival(`UPDATE content_changes SET payload = '{"name":"sửa trước"}', version = version + 1
		WHERE entity_id = $1 AND requested_by = $2`)
	if _, err := submit("sửa sau", &application.Guard{ChangeID: open.ID, Version: 1, ExpectedUpdatedAt: readAt}); code(err) != "VERSION_MISMATCH" || stored() != "sửa trước v2" {
		t.Errorf("two edits of one version: %v, stored %q", err, stored())
	}
}
