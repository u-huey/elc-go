//go:build integration

package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/changes/domain"
)

func TestQuotaIsCountedOneWriterAtATime(t *testing.T) {
	ctx := context.Background()
	e := setup(t)
	module := &racedBrand{}
	e.svc.Register("test_brand", module)
	if _, err := e.pool.Exec(ctx, `WITH sent AS (
			INSERT INTO content_changes (entity_type, entity_id, action, status, version, authors, requested_by, via)
			SELECT 'test_brand', gen_random_uuid(), 'update', 'withdrawn', 1, ARRAY[$1::uuid], $1::uuid, 'mcp' FROM generate_series(1, 48) RETURNING id)
		INSERT INTO content_change_events (change_id, event, actor, via) SELECT id, 'submitted', $1, 'mcp' FROM sent`, e.author); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO mcp_draft_writes (actor, at) VALUES ($1, now()), ($1, now() - interval '1 day')`, e.author); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = e.pool.Exec(ctx, "DELETE FROM mcp_draft_writes WHERE actor = $1", e.author) })
	submit := func(ctx context.Context, name string) error {
		slug := fmt.Sprintf("it-changes-%s-%d", name, time.Now().UnixNano())
		payload, _ := json.Marshal(map[string]string{"name": slug, "slug": slug})
		_, err := e.svc.Submit(ctx, application.SubmitInput{EntityType: "test_brand", Action: domain.ActionCreate, Payload: payload,
			Actor: e.author, Via: domain.ViaMCP, Guard: &application.Guard{CreateKey: map[string]string{"slug": slug}}})
		return err
	}
	var rival error
	module.beforeGuard = func() {
		short, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		defer cancel()
		rival = submit(short, "chen-ngang")
	}
	if err := submit(ctx, "thu-50"); err != nil {
		t.Fatalf("the 50th: %v", err)
	}
	if !errors.Is(rival, context.DeadlineExceeded) {
		t.Errorf("a rival counted before the 50th was saved: %v", rival)
	}
	if err := submit(ctx, "thu-51"); code(err) != "LIMIT_REACHED" {
		t.Errorf("the 51st: %v", err)
	}
}
