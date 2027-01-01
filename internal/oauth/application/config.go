package application

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

type Config struct {
	PublicURL     string
	AppURL        string
	WritesEnabled bool
}

func (c Config) Resource() string {
	return c.PublicURL + "/mcp"
}

func (c Config) AcceptsResources(requested []string) bool {
	for _, resource := range requested {
		if resource != c.Resource() {
			return false
		}
	}
	return true
}

func (c Config) Scopes() []string {
	if c.WritesEnabled {
		return []string{domain.ReadScope, domain.WriteScope}
	}
	return []string{domain.ReadScope}
}

func (c Config) askedScopes(scope string) []string {
	asked := append(strings.Fields(scope), domain.ReadScope)
	return slices.DeleteFunc(c.Scopes(), func(supported string) bool { return !slices.Contains(asked, supported) })
}

func ConfigFromEnv(getenv func(string) string) (config Config, enabled bool, err error) {
	if getenv("MCP_ENABLED") != "true" {
		return Config{}, false, nil
	}
	config = Config{
		PublicURL: getenv("MCP_PUBLIC_URL"), AppURL: getenv("APP_BASE_URL"),
		WritesEnabled: getenv("MCP_WRITES_ENABLED") == "true",
	}
	for name, value := range map[string]string{"MCP_PUBLIC_URL": config.PublicURL, "APP_BASE_URL": config.AppURL} {
		if !isOrigin(value) {
			return Config{}, false, fmt.Errorf("%s must be an https origin without a trailing slash, got %q", name, value)
		}
	}
	return config, true, nil
}

func isOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host != "" && raw == u.Scheme+"://"+u.Host &&
		(u.Scheme == "https" || (u.Scheme == "http" && u.Hostname() == "localhost"))
}
