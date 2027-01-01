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
