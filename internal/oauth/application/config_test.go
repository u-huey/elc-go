package application

import "testing"

func TestConfigFromEnv(t *testing.T) {
	cases := map[string]struct {
		flag, url string
		enabled   bool
		wantErr   bool
	}{
		"unset":          {"", "https://mcp.example.com", false, false},
		"false":          {"false", "https://mcp.example.com", false, false},
		"on":             {"true", "https://mcp.example.com", true, false},
		"on locally":     {"true", "http://localhost:8090", true, false},
		"missing url":    {"true", "", false, true},
		"plain http":     {"true", "http://mcp.example.com", false, true},
		"trailing slash": {"true", "https://mcp.example.com/", false, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{"MCP_ENABLED": c.flag, "MCP_PUBLIC_URL": c.url, "APP_BASE_URL": "https://example.com"}
			_, enabled, err := ConfigFromEnv(func(key string) string { return env[key] })
			if enabled != c.enabled || (err != nil) != c.wantErr {
				t.Fatalf("enabled = %v, err = %v", enabled, err)
			}
		})
	}
}
