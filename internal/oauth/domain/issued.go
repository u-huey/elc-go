package domain

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"regexp"
	"time"
)

const (
	AccessTokenTTL  = time.Hour
	RefreshTokenTTL = 30 * 24 * time.Hour
)

var verifierPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

type IssuedCode struct {
	Request AuthRequest
	UserID  string
	GrantID string
	Used    bool
	Expired bool
}

func (c IssuedCode) Matches(clientID, redirectURI, verifier string) bool {
	return !c.Expired && c.Request.ClientID == clientID && c.Request.RedirectURI == redirectURI &&
		verifierMatches(verifier, c.Request.CodeChallenge)
}

type IssuedRefresh struct {
	GrantID  string
	ClientID string
	Scopes   []string
	Used     bool
	Live     bool
}

type TokenPair struct {
	Access  string
	Refresh string
	Scopes  []string
}

func verifierMatches(verifier, challenge string) bool {
	sum := sha256.Sum256([]byte(verifier))
	return verifierPattern.MatchString(verifier) &&
		subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(challenge)) == 1
}
