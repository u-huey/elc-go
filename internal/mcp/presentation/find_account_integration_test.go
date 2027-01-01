//go:build integration

package presentation_test

import (
	"strings"
	"testing"
)

func (r reader) addAccount(name any, role, status string) {
	r.t.Helper()
	r.gateway.exec(r.t, `INSERT INTO users (email, password_hash, name, role, status)
		VALUES ('mcptk-' || gen_random_uuid() || '@kin.example.com', 'hash', $1, $2, $3)`, name, role, status)
}

func startAccounts(t *testing.T, role string) reader {
	t.Helper()
	r := startReader(t, role)
	clear := func() { r.gateway.exec(t, "DELETE FROM users WHERE email LIKE 'mcptk-%'") }
	clear()
	t.Cleanup(clear)
	r.addAccount("Mcptk Đặng Ánh", "user", "active")
	r.addAccount("Mcptk bí danh anh.kin@kin.example.com", "admin", "active")
	r.addAccount("Mcptk Chủ", "super_admin", "active")
	r.addAccount("Mcptk Khách", "member", "active")
	r.addAccount("Mcptk Đã khoá", "user", "disabled")
	r.addAccount("  ", "user", "active")
	r.addAccount(nil, "user", "active")
	return r
}

func TestFindAccountsShowsOnlyNameAndRole(t *testing.T) {
	for _, role := range []string{"admin", "super_admin"} {
		r := startAccounts(t, role)
		for query, want := range map[string]string{
			"mcptk":              `[{"name":"Mcptk Chủ","role":"super_admin"},{"name":"Mcptk bí danh [email ẩn]","role":"admin"},{"name":"Mcptk Đặng Ánh","role":"user"}]`,
			"dang ANH mcptk":     `[{"name":"Mcptk Đặng Ánh","role":"user"}]`,
			"anh.kin":            `[]`,
			"kin.example.com":    `[]`,
			"mcptk-":             `[]`,
			"mcptk %":            `[]`,
			"mcptk super_admin":  `[]`,
			"mcptk khách":        `[]`,
			"mcptk đã khoá":      `[]`,
			"bi danh [email an]": `[{"name":"Mcptk bí danh [email ẩn]","role":"admin"}]`,
		} {
			if got := asJSON(r.items("find", map[string]any{"type": "account", "query": query})); got != want {
				t.Errorf("%s %q:\ngot  %s\nwant %s", role, query, got, want)
			}
		}
		unnamed := r.items("find", map[string]any{"type": "account", "query": "chua dat ten"})
		if len(unnamed) < 2 || asJSON(unnamed[0]) != `{"name":"chưa đặt tên","role":"user"}` {
			t.Errorf("unnamed = %v", unnamed)
		}
		result := r.call("find", map[string]any{"type": "account", "query": "mcptk", "limit": 1})
		if got := asJSON(result.StructuredContent); got != `{"items":[{"name":"Mcptk Chủ","role":"super_admin"}],"total":3}` {
			t.Errorf("limit 1: %s", got)
		}
		if all := textOf(r.call("find", map[string]any{"type": "account", "limit": 20})); strings.Contains(all, "@") {
			t.Errorf("an email is shown: %s", all)
		}
		for name, args := range map[string]map[string]any{
			"status":     {"type": "account", "status": "all"},
			"many rows":  {"type": "account", "limit": 21},
			"other type": {"type": "user"},
		} {
			if !r.call("find", args).IsError {
				t.Errorf("%s: accepted", name)
			}
		}
		if !r.call("get", map[string]any{"type": "account", "ids": []string{"x"}}).IsError {
			t.Error("get opens an account")
		}
	}
}

func TestFindAccountsIsForAdminsOnly(t *testing.T) {
	r := startAccounts(t, "user")
	for _, args := range []map[string]any{{"type": "account"}, {"type": "account", "query": "mcptk"}, {"type": "account", "status": "all"}} {
		result := r.call("find", args)
		if !result.IsError || result.StructuredContent != nil || textOf(result) != "chỉ admin trở lên xem được tài khoản" {
			t.Errorf("%v: %s", args, textOf(result))
		}
	}
	var refused int
	if err := r.gateway.pool.QueryRow(t.Context(), "SELECT count(*) FROM mcp_audit WHERE action = 'find' AND outcome = 'forbidden' AND entity_type IS NULL").Scan(&refused); err != nil || refused != 3 {
		t.Errorf("audited refusals = %d, %v", refused, err)
	}
}
