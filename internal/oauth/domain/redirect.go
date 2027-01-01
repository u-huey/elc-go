package domain

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

var hostedRedirects = []string{
	"https://claude.ai/api/mcp/auth_callback",
	"https://claude.com/api/mcp/auth_callback",
}

var loopbackHosts = []string{"localhost", "127.0.0.1", "::1"}

func AllowedRedirect(raw string) bool {
	return slices.Contains(hostedRedirects, raw) || isLoopback(raw)
}

func (c Client) AcceptsRedirect(raw string) bool {
	return AllowedRedirect(raw) && slices.ContainsFunc(c.RedirectURIs, func(registered string) bool {
		return registered == raw || sameLoopbackExceptPort(registered, raw)
	})
}

func sameLoopbackExceptPort(registered, requested string) bool {
	if !isLoopback(registered) || !isLoopback(requested) {
		return false
	}
	a, _ := url.Parse(registered)
	b, _ := url.Parse(requested)
	return a.Hostname() == b.Hostname() && a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery
}

func isLoopback(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "http" && u.User == nil && !strings.Contains(raw, "#") && validPort(u) &&
		slices.Contains(loopbackHosts, u.Hostname())
}

func validPort(u *url.URL) bool {
	if u.Port() == "" {
		return !strings.HasSuffix(u.Host, ":")
	}
	port, err := strconv.Atoi(u.Port())
	return err == nil && port >= 1 && port <= 65535
}
