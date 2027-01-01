package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func main() {
	if err := run(context.Background(), os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, "seo-report-import:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, input io.Reader) error {
	raw, err := io.ReadAll(io.LimitReader(input, domain.MaxSEOReportBytes+1))
	if err != nil {
		return err
	}
	report, err := domain.ParseSEOReport(raw)
	if err != nil {
		return err
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	pool, err := db.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	if err := infrastructure.UpsertSEOReport(ctx, pool, report); err != nil {
		return err
	}
	fmt.Println("seo-report-import: saved", report.MeasuredOn)
	return nil
}
