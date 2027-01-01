//go:build integration

package infrastructure

import (
	"context"
	"testing"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

func TestAddRegisteredClientStopsAtCap(t *testing.T) {
	c := connect(t)
	c.exec(t, "UPDATE mcp_clients SET last_used_at = now()")
	client := domain.Client{Source: domain.RegisteredClient, Name: "App", RedirectURIs: []string{"http://localhost/callback"}}
	client.ID = "first"
	if added, err := c.repo.AddRegisteredClient(context.Background(), client, 1); err != nil || !added {
		t.Fatalf("under the cap: added = %v, err = %v", added, err)
	}
	client.ID = "second"
	if added, err := c.repo.AddRegisteredClient(context.Background(), client, 1); err != nil || added {
		t.Fatalf("over the cap: added = %v, err = %v", added, err)
	}
}
