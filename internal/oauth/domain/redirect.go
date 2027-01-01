package domain

import (
	"net/url"
	"slices"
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
	return err == nil && u.Scheme == "http" && u.User == nil && u.Fragment == "" &&
		slices.Contains(loopbackHosts, u.Hostname())
}
