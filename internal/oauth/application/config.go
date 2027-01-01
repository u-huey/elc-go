package application

import (
	"fmt"
	"net/url"
)

type Config struct {
	PublicURL string
}

func (c Config) Resource() string {
	return c.PublicURL + "/mcp"
}

func ConfigFromEnv(getenv func(string) string) (config Config, enabled bool, err error) {
	if getenv("MCP_ENABLED") != "true" {
		return Config{}, false, nil
	}
	raw := getenv("MCP_PUBLIC_URL")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || raw != u.Scheme+"://"+u.Host ||
		(u.Scheme != "https" && u.Hostname() != "localhost") {
		return Config{}, false, fmt.Errorf("MCP_PUBLIC_URL must be an https origin without a trailing slash, got %q", raw)
	}
	return Config{PublicURL: raw}, true, nil
}
