//go:build integration

package infrastructure

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type connection struct {
	tx       pgx.Tx
	repo     *Repository
	userID   string
	grantID  string
	rawToken string
}

func connect(t *testing.T) connection {
	t.Helper()
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	c := connection{tx: tx, repo: NewRepository(tx)}
	if err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash, name, role)
		VALUES ('mcp-oauth@example.com', 'hash', 'Nhân viên', 'user') RETURNING id`).Scan(&c.userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	c.exec(t, `INSERT INTO mcp_clients (client_id, source, name, redirect_uris)
		VALUES ('client-1', 'dcr', 'Claude', ARRAY['http://localhost/callback'])`)
	c.grantID, err = c.repo.CreateGrant(ctx, domain.Grant{
		ClientID: "client-1", UserID: c.userID, RedirectHost: "localhost", Scopes: []string{"elc.read"},
	})
	if err != nil {
		t.Fatalf("create grant: %v", err)
	}
	c.rawToken = c.addToken(t, domain.AccessToken, time.Hour)
	return c
}

func (c connection) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := c.tx.Exec(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (c connection) addToken(t *testing.T, kind domain.TokenKind, ttl time.Duration) string {
	t.Helper()
	raw, hash, err := authdomain.GenerateSecureToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.repo.AddToken(context.Background(), domain.Token{GrantID: c.grantID, Kind: kind, Hash: hash, TTL: ttl}); err != nil {
		t.Fatalf("add token: %v", err)
	}
	return raw
}

func (c connection) authenticate(raw string) (domain.Identity, error) {
	return application.NewService(c.repo).Authenticate(context.Background(), raw)
}

func (c connection) mustReject(t *testing.T, raw string) {
	t.Helper()
	_, err := c.authenticate(raw)
	var appErr *apperr.AppError
	if !errors.As(err, &appErr) || appErr.Status != 401 {
		t.Fatalf("want 401, got %v", err)
	}
}

func TestAuthenticateReturnsIdentityAndMarksUse(t *testing.T) {
	c := connect(t)
	got, err := c.authenticate(c.rawToken)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if got.UserID != c.userID || got.Role != "user" || got.Name != "Nhân viên" || got.GrantID != c.grantID ||
		got.ClientID != "client-1" || len(got.Scopes) != 1 || got.Scopes[0] != "elc.read" {
		t.Fatalf("identity = %+v", got)
	}
	var used bool
	if err := c.tx.QueryRow(context.Background(), "SELECT last_used_at IS NOT NULL FROM mcp_grants WHERE id = $1", c.grantID).Scan(&used); err != nil || !used {
		t.Fatalf("last_used_at not set: %v", err)
	}
}

func TestAuthenticateRejects(t *testing.T) {
	cases := map[string]func(t *testing.T, c connection) string{
		"unknown token": func(t *testing.T, c connection) string { return "unknown" },
		"expired token": func(t *testing.T, c connection) string {
			return c.addToken(t, domain.AccessToken, -time.Second)
		},
		"refresh token": func(t *testing.T, c connection) string {
			return c.addToken(t, domain.RefreshToken, time.Hour)
		},
		"revoked connection": func(t *testing.T, c connection) string {
			if err := c.repo.RevokeGrant(context.Background(), c.grantID, domain.Disconnected); err != nil {
				t.Fatal(err)
			}
			return c.rawToken
		},
		"disabled account without trigger": func(t *testing.T, c connection) string {
			c.exec(t, "ALTER TABLE users DISABLE TRIGGER trg_mcp_revoke_grants")
			c.exec(t, "UPDATE users SET status = 'disabled' WHERE id = $1", c.userID)
			return c.rawToken
		},
		"member without trigger": func(t *testing.T, c connection) string {
			c.exec(t, "ALTER TABLE users DISABLE TRIGGER trg_mcp_revoke_grants")
			c.exec(t, "UPDATE users SET role = 'member' WHERE id = $1", c.userID)
			return c.rawToken
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			c := connect(t)
			c.mustReject(t, prepare(t, c))
		})
	}
}

func TestLosingAccessRevokesConnectionForGood(t *testing.T) {
	cases := map[string][2]string{
		"disabled": {"UPDATE users SET status = 'disabled' WHERE id = $1", "UPDATE users SET status = 'active' WHERE id = $1"},
		"demoted":  {"UPDATE users SET role = 'member' WHERE id = $1", "UPDATE users SET role = 'user' WHERE id = $1"},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			c := connect(t)
			c.exec(t, change[0], c.userID)
			c.exec(t, change[1], c.userID)
			c.mustReject(t, c.rawToken)
		})
	}
}

func TestChangingRoleWithinStaffKeepsConnection(t *testing.T) {
	c := connect(t)
	c.exec(t, "UPDATE users SET role = 'admin' WHERE id = $1", c.userID)
	got, err := c.authenticate(c.rawToken)
	if err != nil || got.Role != "admin" {
		t.Fatalf("role = %q, err = %v", got.Role, err)
	}
}

func TestCreateGrantRefusesMemberAndDisabled(t *testing.T) {
	for name, change := range map[string]string{
		"member":   "UPDATE users SET role = 'member' WHERE id = $1",
		"disabled": "UPDATE users SET status = 'disabled' WHERE id = $1",
	} {
		t.Run(name, func(t *testing.T) {
			c := connect(t)
			c.exec(t, change, c.userID)
			_, err := c.repo.CreateGrant(context.Background(), domain.Grant{
				ClientID: "client-1", UserID: c.userID, RedirectHost: "localhost", Scopes: []string{"elc.read"},
			})
			var appErr *apperr.AppError
			if !errors.As(err, &appErr) || appErr.Status != 403 {
				t.Fatalf("want 403, got %v", err)
			}
		})
	}
}

func TestDatabaseRefusesRawToken(t *testing.T) {
	c := connect(t)
	raw, _, err := authdomain.GenerateSecureToken()
	if err != nil {
		t.Fatal(err)
	}
	err = c.repo.AddToken(context.Background(), domain.Token{GrantID: c.grantID, Kind: domain.AccessToken, Hash: raw, TTL: time.Hour})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("want check violation, got %v", err)
	}
}

func TestRecordAudit(t *testing.T) {
	c := connect(t)
	err := application.NewService(c.repo).RecordAudit(context.Background(), domain.AuditEntry{
		UserID: c.userID, GrantID: c.grantID, Action: "find", Outcome: "ok", Duration: 12 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("record audit: %v", err)
	}
	var ms int
	if err := c.tx.QueryRow(context.Background(), "SELECT duration_ms FROM mcp_audit WHERE grant_id = $1 AND action = 'find'", c.grantID).Scan(&ms); err != nil || ms != 12 {
		t.Fatalf("duration = %d, err = %v", ms, err)
	}
}
