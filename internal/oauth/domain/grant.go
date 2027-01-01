package domain

import "time"

type TokenKind string

const (
	AccessToken  TokenKind = "access"
	RefreshToken TokenKind = "refresh"
)

type RevokeReason string

const (
	Disconnected  RevokeReason = "disconnected"
	CodeReused    RevokeReason = "code_reused"
	RefreshReused RevokeReason = "refresh_reused"
)

type Grant struct {
	ID           string
	ClientID     string
	UserID       string
	RedirectHost string
	Scopes       []string
}

type Token struct {
	GrantID string
	Kind    TokenKind
	Hash    string
	TTL     time.Duration
}

type Identity struct {
	UserID   string
	Role     string
	Name     string
	GrantID  string
	ClientID string
	Scopes   []string
}

type AuditEntry struct {
	UserID   string
	GrantID  string
	Action   string
	Outcome  string
	Duration time.Duration

	EntityType string
	EntityID   string
	ChangeID   string
}
