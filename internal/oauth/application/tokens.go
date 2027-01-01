package application

import (
	"context"
	"errors"
	"time"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Tokens struct {
	repo domain.TokenRepository
}

func NewTokens(repo domain.TokenRepository) *Tokens {
	return &Tokens{repo: repo}
}

func (t *Tokens) ExchangeCode(ctx context.Context, rawCode, clientID, redirectURI, verifier string) (domain.TokenPair, error) {
	codeHash := authdomain.HashToken(rawCode)
	return t.issue(ctx, func(repo domain.TokenRepository) (pair domain.TokenPair, reused bool, err error) {
		code, err := repo.LockCode(ctx, codeHash)
		if err != nil {
			return pair, false, err
		}
		if code != nil && code.Used {
			return pair, true, repo.RevokeGrant(ctx, code.GrantID, domain.CodeReused)
		}
		if code == nil || !code.Matches(clientID, redirectURI, verifier) {
			return pair, false, domain.InvalidGrant()
		}
		grantID, err := repo.CreateGrant(ctx, domain.Grant{
			ClientID: clientID, UserID: code.UserID,
			RedirectHost: domain.RedirectHost(redirectURI), Scopes: code.Request.Scopes,
		})
		if isForbidden(err) {
			return pair, false, domain.InvalidGrant()
		}
		if err != nil {
			return pair, false, err
		}
		if err := repo.UseCode(ctx, codeHash, grantID); err != nil {
			return pair, false, err
		}
		pair, err = addTokens(ctx, repo, grantID, code.Request.Scopes)
		return pair, false, err
	})
}

func (t *Tokens) Refresh(ctx context.Context, rawToken, clientID string) (domain.TokenPair, error) {
	tokenHash := authdomain.HashToken(rawToken)
	return t.issue(ctx, func(repo domain.TokenRepository) (pair domain.TokenPair, reused bool, err error) {
		token, err := repo.LockRefreshToken(ctx, tokenHash)
		if err != nil {
			return pair, false, err
		}
		if token != nil && token.Used {
			return pair, true, repo.RevokeGrant(ctx, token.GrantID, domain.RefreshReused)
		}
		if token == nil || !token.Live || token.ClientID != clientID {
			return pair, false, domain.InvalidGrant()
		}
		if err := repo.UseRefreshToken(ctx, tokenHash); err != nil {
			return pair, false, err
		}
		pair, err = addTokens(ctx, repo, token.GrantID, token.Scopes)
		return pair, false, err
	})
}

func (t *Tokens) issue(ctx context.Context, step func(domain.TokenRepository) (domain.TokenPair, bool, error)) (domain.TokenPair, error) {
	var pair domain.TokenPair
	var reused bool
	err := t.repo.InTx(ctx, func(repo domain.TokenRepository) (err error) {
		pair, reused, err = step(repo)
		return err
	})
	if err != nil {
		return domain.TokenPair{}, err
	}
	if reused {
		return domain.TokenPair{}, domain.InvalidGrant()
	}
	return pair, nil
}

func addTokens(ctx context.Context, repo domain.TokenRepository, grantID string, scopes []string) (domain.TokenPair, error) {
	access, err := addToken(ctx, repo, grantID, domain.AccessToken, domain.AccessTokenTTL)
	if err != nil {
		return domain.TokenPair{}, err
	}
	refresh, err := addToken(ctx, repo, grantID, domain.RefreshToken, domain.RefreshTokenTTL)
	return domain.TokenPair{Access: access, Refresh: refresh, Scopes: scopes}, err
}

func addToken(ctx context.Context, repo domain.TokenRepository, grantID string, kind domain.TokenKind, ttl time.Duration) (string, error) {
	raw, hash, err := authdomain.GenerateSecureToken()
	if err != nil {
		return "", err
	}
	return raw, repo.AddToken(ctx, domain.Token{GrantID: grantID, Kind: kind, Hash: hash, TTL: ttl})
}

func isForbidden(err error) bool {
	var appErr *apperr.AppError
	return errors.As(err, &appErr) && appErr.Status == 403
}
