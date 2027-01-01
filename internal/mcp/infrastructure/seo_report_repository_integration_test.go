//go:build integration

package infrastructure

import (
	"context"
	"os"
	"testing"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func TestUpsertSEOReportReplacesSameDay(t *testing.T) {
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	const day = "1999-01-01"
	clean := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM seo_reports WHERE measured_on = $1`, day); err != nil {
			t.Fatalf("clean: %v", err)
		}
	}
	clean()
	defer clean()

	for _, data := range []string{`{"v": 1}`, `{"v": 2}`} {
		if err := UpsertSEOReport(ctx, pool, domain.SEOReport{MeasuredOn: day, Data: []byte(data)}); err != nil {
			t.Fatalf("upsert %s: %v", data, err)
		}
	}

	var rows int
	var latest string
	err = pool.QueryRow(ctx, `SELECT count(*), max(data->>'v') FROM seo_reports WHERE measured_on = $1`, day).Scan(&rows, &latest)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if rows != 1 || latest != "2" {
		t.Errorf("rows=%d latest=%s, want 1 row with the second data", rows, latest)
	}
}
