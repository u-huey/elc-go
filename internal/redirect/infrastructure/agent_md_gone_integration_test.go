//go:build integration

package infrastructure

import (
	"context"
	"slices"
	"testing"

	"github.com/u-huey/elc-go/internal/redirect/domain"
)

func TestRemovedAgentMarkdownRoutesAreGoneRows(t *testing.T) {
	rows, err := NewPostgresRepository(routingPool(t)).RoutingRows(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/agent-md/dich-vu", "/agent-md/du-an", "/agent-md/form", "/agent-md/gone", "/agent-md/home", "/agent-md/san-pham", "/agent-md/thong-tin", "/agent-md/tin-tuc"} {
		if want := (domain.RouteRow{Path: path, Status: domain.StatusGone}); !slices.Contains(rows, want) {
			t.Errorf("%v is missing from the routing rows", want)
		}
	}
}
