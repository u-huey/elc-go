//go:build integration

package infrastructure

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/oauth/application"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const (
	parallelRounds    = 20
	parallelClient    = "parallel-client"
	parallelCallback  = "http://localhost/callback"
	parallelVerifier  = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	parallelChallenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
)

type parallel struct {
	t      *testing.T
	pool   *pgxpool.Pool
	repo   *Repository
	tokens *application.Tokens
	userID string
}

func startParallel(t *testing.T) parallel {
	t.Helper()
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	repo := NewRepository(pool)
	p := parallel{t: t, pool: pool, repo: repo, tokens: application.NewTokens(repo)}
	clean := func() {
		p.exec("DELETE FROM users WHERE email = 'mcp-parallel@example.com'")
		p.exec("DELETE FROM mcp_clients WHERE client_id = $1", parallelClient)
	}
	clean()
	t.Cleanup(clean)
	p.exec("INSERT INTO mcp_clients (client_id, source, name, redirect_uris) VALUES ($1, 'dcr', 'App', ARRAY[$2])",
		parallelClient, parallelCallback)
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, name, role)
		VALUES ('mcp-parallel@example.com', 'hash', 'Nhân viên', 'user') RETURNING id`).Scan(&p.userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return p
}

func (p parallel) exec(query string, args ...any) {
	p.t.Helper()
	if _, err := p.pool.Exec(context.Background(), query, args...); err != nil {
		p.t.Fatalf("%s: %v", query, err)
	}
}

func (p parallel) code() (raw, hash string) {
	p.t.Helper()
	raw, hash, err := authdomain.GenerateSecureToken()
	if err != nil {
		p.t.Fatal(err)
	}
	p.exec(`INSERT INTO mcp_auth_requests (client_id, redirect_uri, scopes, code_challenge, expires_at,
			user_id, decided_at, code_hash, code_expires_at)
		VALUES ($1, $2, ARRAY['elc.read'], $3, now() + interval '10 minutes', $4, now(), $5, now() + interval '1 minute')`,
		parallelClient, parallelCallback, parallelChallenge, p.userID, hash)
	return raw, hash
}

func (p parallel) exchange(code string) (domain.TokenPair, error) {
	return p.tokens.ExchangeCode(context.Background(), code, parallelClient, parallelCallback, parallelVerifier)
}

func (p parallel) grant() string {
	p.t.Helper()
	id, err := p.repo.CreateGrant(context.Background(), domain.Grant{
		ClientID: parallelClient, UserID: p.userID, RedirectHost: "localhost", Scopes: []string{domain.ReadScope},
	})
	if err != nil {
		p.t.Fatal(err)
	}
	return id
}

func (p parallel) liveGrants() (live int) {
	p.t.Helper()
	if err := p.pool.QueryRow(context.Background(),
		"SELECT count(*) FROM mcp_grants WHERE user_id = $1 AND revoked_at IS NULL", p.userID).Scan(&live); err != nil {
		p.t.Fatal(err)
	}
	return live
}

func (p parallel) onlyOneWins(call func() error) {
	p.t.Helper()
	var results [2]error
	var done sync.WaitGroup
	start := make(chan struct{})
	for i := range results {
		done.Go(func() {
			<-start
			results[i] = call()
		})
	}
	close(start)
	done.Wait()
	won := 0
	for _, err := range results {
		var refused *domain.OAuthError
		switch {
		case err == nil:
			won++
		case !errors.As(err, &refused) || refused.Code != "invalid_grant":
			p.t.Fatalf("loser: %v", err)
		}
	}
	if won != 1 {
		p.t.Fatalf("%d of 2 parallel calls won, want 1", won)
	}
}

func TestParallelExchangeIsReuse(t *testing.T) {
	p := startParallel(t)
	for range parallelRounds {
		code, _ := p.code()
		p.onlyOneWins(func() error { _, err := p.exchange(code); return err })
		if live := p.liveGrants(); live != 0 {
			t.Fatalf("%d connections survive a code used twice at once", live)
		}
	}
}

func TestParallelRefreshIsReuse(t *testing.T) {
	p := startParallel(t)
	for range parallelRounds {
		code, _ := p.code()
		pair, err := p.exchange(code)
		if err != nil {
			t.Fatal(err)
		}
		p.onlyOneWins(func() error {
			_, err := p.tokens.Refresh(context.Background(), pair.Refresh, parallelClient)
			return err
		})
		if live := p.liveGrants(); live != 0 {
			t.Fatalf("%d connections survive a refresh token used twice at once", live)
		}
	}
}

func TestParallelUseMarksOnce(t *testing.T) {
	p := startParallel(t)
	ctx := context.Background()
	grantID := p.grant()
	_, codeHash := p.code()
	p.onlyOneWins(func() error { return p.repo.UseCode(ctx, codeHash, grantID) })

	_, refreshHash, err := authdomain.GenerateSecureToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.repo.AddToken(ctx, domain.Token{GrantID: grantID, Kind: domain.RefreshToken, Hash: refreshHash, TTL: time.Hour}); err != nil {
		t.Fatal(err)
	}
	p.onlyOneWins(func() error { return p.repo.UseRefreshToken(ctx, refreshHash) })
}

func TestLockCodeHoldsAccountFirst(t *testing.T) {
	p := startParallel(t)
	ctx := context.Background()
	_, codeHash := p.code()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := NewRepository(tx).LockCode(ctx, codeHash); err != nil {
		t.Fatal(err)
	}
	_, err = p.pool.Exec(ctx, "SELECT 1 FROM users WHERE id = $1 FOR UPDATE NOWAIT", p.userID)
	var locked *pgconn.PgError
	if !errors.As(err, &locked) || locked.Code != "55P03" {
		t.Fatalf("account is free while its code is locked: %v", err)
	}
}
