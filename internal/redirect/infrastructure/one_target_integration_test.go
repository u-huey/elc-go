//go:build integration

package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/redirect/application"
	"github.com/u-huey/elc-go/internal/redirect/domain"
)

const (
	composed   = r17 + "/m\u00e1y"
	decomposed = r17 + "/ma\u0301y"
	insertPair = `INSERT INTO redirects (from_path, to_path) VALUES ($1, $2), ($3, $4)`
)

func wantRefused(t *testing.T, err error, path string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "SQLSTATE 23505") || !strings.Contains(err.Error(), path) {
		t.Fatalf("want a 23505 naming %s, got %v", path, err)
	}
}

func TestRouteKeyMatchesTheWebRouter(t *testing.T) {
	pool := routingPool(t)
	for path, want := range map[string]string{
		"/a/": "/a", "/": "/", "//": "/", "/a%2fb": "/a%2Fb", "/%zz": "/%zz", "/%": "/%", "/100%/x-%61": "/100%/x-a",
		"/m\u00e1y": "/m\u00e1y", "/ma\u0301y": "/m\u00e1y", "/m%C3%A1y/": "/m\u00e1y", "/ma%CC%81y": "/m\u00e1y",
		"/%C3%A1%zz": "/\u00e1%zz",
	} {
		var got string
		if err := pool.QueryRow(context.Background(), `SELECT elc_route_key($1)`, path).Scan(&got); err != nil || got != want {
			t.Errorf("key of %q = %q, want %q (%v)", path, got, want, err)
		}
	}
	for target, want := range map[string]string{
		"/ma\u0301y/?q=%61#x": "/m\u00e1y?q=%61#x", "https://example.com/ma\u0301y/": "https://example.com/ma\u0301y/",
	} {
		var got string
		if err := pool.QueryRow(context.Background(), `SELECT elc_route_target_key($1)`, target).Scan(&got); err != nil || got != want {
			t.Errorf("target key of %q = %q, want %q (%v)", target, got, want, err)
		}
	}
}

func TestOnePathHasOneTarget(t *testing.T) {
	pool, _, _ := releasePool(t)
	ctx := context.Background()
	pair := func(first, second string) error {
		_, err := pool.Exec(ctx, insertPair, composed, first, decomposed, second)
		return err
	}
	wantRefused(t, pair("/a", "/b"), composed)
	if err := pair("/dich-m\u00e1y", "/dich-ma\u0301y/"); err != nil {
		t.Fatalf("one target in two spellings: %v", err)
	}
	exec(t, pool, `UPDATE redirects SET to_path = '/c' WHERE from_path IN ($1, $2)`, composed, decomposed)
	_, err := pool.Exec(ctx, `UPDATE redirects SET to_path = '/d' WHERE from_path = $1`, composed)
	wantRefused(t, err, composed)

	exec(t, pool, `UPDATE redirects SET to_path = '/d', is_active = false WHERE from_path = $1`, composed)
	_, err = pool.Exec(ctx, `UPDATE redirects SET is_active = true WHERE from_path = $1`, composed)
	wantRefused(t, err, composed)
}

func TestConcurrentWritesCannotSplitAPath(t *testing.T) {
	pool, _, _ := releasePool(t)
	ctx := context.Background()
	first, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback(ctx)
	for _, sql := range []string{`INSERT INTO redirects (from_path, to_path) VALUES ('` + composed + `', '/a')`, `SET CONSTRAINTS ALL IMMEDIATE`} {
		if _, err := first.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	second := make(chan error, 1)
	go func() {
		_, err := pool.Exec(ctx, `INSERT INTO redirects (from_path, to_path) VALUES ($1, '/b')`, decomposed)
		second <- err
	}()
	select {
	case err := <-second:
		t.Fatalf("the second write did not wait: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, <-second, composed)
}

func TestReleaseEditsBothSpellingsTogether(t *testing.T) {
	pool, repo, actor := releasePool(t)
	ctx := context.Background()
	exec(t, pool, insertPair, composed, "/a", decomposed, "/a")
	retarget := func(from, to string) {
		t.Helper()
		r, err := repo.GetByFrom(ctx, from)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := application.DraftUpdate(ctx, repo, actor, domain.UpdateRedirectInput{ID: r.ID(), ToPath: &to}); err != nil {
			t.Fatal(err)
		}
	}
	retarget(composed, "/b")
	for _, commit := range []bool{false, true} {
		_, err := application.PublishDraft(ctx, repo, actor, "", commit)
		wantRefused(t, err, composed)
	}
	retarget(decomposed, "/b")
	if _, err := application.PublishDraft(ctx, repo, actor, "", false); err != nil {
		t.Fatalf("preview: %v", err)
	}
	publish(t, repo, actor)
	if n := countOf(t, pool, `SELECT count(*) FROM redirects WHERE from_path IN ($1, $2) AND to_path = '/b'`, composed, decomposed); n != 2 {
		t.Fatalf("%d of 2 rows point to the new target", n)
	}
}

func TestSlugChangeMovesBothSpellings(t *testing.T) {
	pool, _, _ := releasePool(t)
	exec(t, pool, insertPair, composed, r17+"/old", decomposed, r17+"/old")
	renameSlug(t, pool, "old", "new")
	if n := countOf(t, pool, `SELECT count(*) FROM redirects WHERE to_path = $1`, r17+"/new"); n != 3 {
		t.Fatalf("%d of 3 rows point to the new slug", n)
	}
}

func TestOneTargetMigrationKeepsExistingPairs(t *testing.T) {
	pool, _, _ := releasePool(t)
	rows := func(t *testing.T, pool *pgxpool.Pool) (all string) {
		t.Helper()
		if err := pool.QueryRow(context.Background(), `SELECT string_agg(x::text, E'\n' ORDER BY id) FROM redirects x`).Scan(&all); err != nil {
			t.Fatal(err)
		}
		return all
	}
	runMigration(t, pool, "000016_one_target_per_path.down.sql")
	for i := range 8 {
		exec(t, pool, insertPair, fmt.Sprint(composed, i), "/a", fmt.Sprint(decomposed, i), "/a")
	}
	before := rows(t, pool)
	runMigration(t, pool, "000016_one_target_per_path.up.sql")
	if rows(t, pool) != before {
		t.Fatal("the migration changed rows")
	}
	exec(t, pool, `UPDATE redirects SET is_active = is_active, to_path = to_path WHERE from_path LIKE $1`, r17+"%")
	_, err := pool.Exec(context.Background(), `UPDATE redirects SET to_path = '/b' WHERE from_path = $1`, composed+"0")
	wantRefused(t, err, composed+"0")
}
