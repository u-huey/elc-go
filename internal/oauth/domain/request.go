package domain

import (
	"net/url"
	"regexp"
	"time"
)

const RequestTTL = 10 * time.Minute

var challengePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type AuthRequest struct {
	ClientID      string
	RedirectURI   string
	State         string
	Scopes        []string
	CodeChallenge string
}

func ValidChallenge(challenge, method string) bool {
	return method == "S256" && challengePattern.MatchString(challenge)
}

func (r AuthRequest) Callback(issuer string, params map[string]string) string {
	u, err := url.Parse(r.RedirectURI)
	if err != nil {
		return ""
	}
	query := u.Query()
	for key, value := range params {
		query.Set(key, value)
	}
	if r.State != "" {
		query.Set("state", r.State)
	}
	query.Set("iss", issuer)
	u.RawQuery = query.Encode()
	return u.String()
}
