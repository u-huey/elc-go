//go:build integration

package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/application"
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

func TestPurgeKeepsWhatIsStillNeeded(t *testing.T) {
	c := connect(t)
	c.exec(t, "UPDATE mcp_clients SET created_at = now() - interval '2 days'")
	c.exec(t, `INSERT INTO mcp_clients (client_id, source, name, redirect_uris, created_at) VALUES
		('stale', 'dcr', 'App', ARRAY['http://localhost/callback'], now() - interval '25 hours'),
		('recent', 'dcr', 'App', ARRAY['http://localhost/callback'], now() - interval '23 hours')`)
	c.addToken(t, domain.RefreshToken, -time.Second)
	c.exec(t, `INSERT INTO mcp_audit (at, action, outcome, duration_ms) VALUES
		(now() - interval '13 months', 'old', 'ok', 1), (now() - interval '11 months', 'kept', 'ok', 1)`)

	if err := c.repo.Purge(context.Background()); err != nil {
		t.Fatalf("purge: %v", err)
	}

	for query, want := range map[string]int{
		"SELECT count(*) FROM mcp_clients WHERE client_id = 'stale'":                 0,
		"SELECT count(*) FROM mcp_clients WHERE client_id IN ('recent', 'client-1')": 2,
		"SELECT count(*) FROM mcp_tokens WHERE expires_at < now()":                   0,
		"SELECT count(*) FROM mcp_audit WHERE action = 'old'":                        0,
		"SELECT count(*) FROM mcp_audit WHERE action = 'kept'":                       1,
	} {
		var got int
		if err := c.tx.QueryRow(context.Background(), query).Scan(&got); err != nil || got != want {
			t.Errorf("%s = %d, want %d (%v)", query, got, want, err)
		}
	}
	if _, err := c.authenticate(c.rawToken); err != nil {
		t.Errorf("live token lost: %v", err)
	}
}

func TestPurgeKeepsClientBeingAuthorized(t *testing.T) {
	c := connect(t)
	c.exec(t, `INSERT INTO mcp_clients (client_id, source, name, redirect_uris, created_at)
		SELECT id, 'dcr', 'App', ARRAY['http://localhost/callback'], now() - interval '25 hours'
		FROM unnest(ARRAY['waiting', 'abandoned']) id`)
	c.exec(t, `INSERT INTO mcp_auth_requests (client_id, redirect_uri, scopes, code_challenge, expires_at) VALUES
		('waiting', 'http://localhost/callback', ARRAY['elc.read'], repeat('a', 43), now() + interval '5 minutes'),
		('abandoned', 'http://localhost/callback', ARRAY['elc.read'], repeat('a', 43), now() - interval '5 minutes')`)
	if err := c.repo.Purge(context.Background()); err != nil {
		t.Fatalf("purge: %v", err)
	}
	var left []string
	if err := c.tx.QueryRow(context.Background(), `SELECT array_agg(client_id) FROM mcp_auth_requests
		WHERE client_id IN ('waiting', 'abandoned')`).Scan(&left); err != nil ||
		len(left) != 1 || left[0] != "waiting" {
		t.Fatalf("requests left = %v, err = %v", left, err)
	}
}

func TestResolvingDocumentClientRestartsUnusedPeriod(t *testing.T) {
	const id = "https://claude.ai/oauth/client"
	c := connect(t)
	documents := fixedDocument{ClientID: id, RedirectURIs: []string{"http://localhost/callback"}}
	clients := application.NewClients(c.repo, documents)
	for range 2 {
		if _, err := clients.Resolve(context.Background(), id); err != nil {
			t.Fatalf("resolve: %v", err)
		}
		var fresh bool
		if err := c.tx.QueryRow(context.Background(), "SELECT created_at = now() FROM mcp_clients WHERE client_id = $1", id).Scan(&fresh); err != nil || !fresh {
			t.Fatalf("fresh = %v, err = %v", fresh, err)
		}
		c.exec(t, "UPDATE mcp_clients SET created_at = now() - interval '25 hours' WHERE client_id = $1", id)
	}
}

func TestResolveDocumentClientRefreshesStoredCopy(t *testing.T) {
	const id = "https://claude.ai/oauth/client"
	c := connect(t)
	for _, name := range []string{"Claude", "Claude mới"} {
		documents := fixedDocument{ClientID: id, Name: name, RedirectURIs: []string{"http://localhost/callback"}}
		if _, err := application.NewClients(c.repo, documents).Resolve(context.Background(), id); err != nil {
			t.Fatalf("resolve: %v", err)
		}
		stored, err := c.repo.FindClient(context.Background(), id)
		if err != nil || stored == nil || stored.Name != name || stored.Source != domain.DocumentClient {
			t.Fatalf("stored = %+v, err = %v", stored, err)
		}
	}
}

type fixedDocument domain.ClientMetadata

func (d fixedDocument) Fetch(context.Context, string) (domain.ClientMetadata, error) {
	return domain.ClientMetadata(d), nil
}
