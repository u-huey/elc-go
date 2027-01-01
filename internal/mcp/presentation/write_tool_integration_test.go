//go:build integration

package presentation_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/mcp/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type writeInput struct {
	Fail bool `json:"fail,omitempty"`
}

func fakeWriteTools(writes *int) []presentation.Tool {
	write := func(_ context.Context, in writeInput) (whoami, presentation.ChangeRef, error) {
		if in.Fail {
			return whoami{}, presentation.ChangeRef{}, apperr.NewConflictError("bản gốc đã đổi")
		}
		*writes++
		return whoami{}, presentation.ChangeRef{}, nil
	}
	return append(fakeTools(),
		presentation.WriteGuideTool("guide", "Cách ghi", authdomain.CanWriteContent,
			func(context.Context, noInput) (whoami, error) { return whoami{}, nil }),
		presentation.WriteTool("write", "Ghi", authdomain.CanWriteContent, write),
		presentation.WriteTool("admin_write", "Ghi của admin", authdomain.CanDeleteContent, write),
	)
}

func (g gateway) setScopes(t *testing.T, s staff, scopes ...string) {
	t.Helper()
	g.exec(t, "UPDATE mcp_grants SET scopes = $2 WHERE id = $1", s.grantID, scopes)
}

func callWrite(session *sdk.ClientSession, name string, args map[string]any) (*sdk.CallToolResult, error) {
	return session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
}

func TestWriteToolsNeedFlagScopeAndRole(t *testing.T) {
	var writes int
	on := startGatewayWith(t, writesConfig, fakeWriteTools(&writes))
	off := startGatewayWith(t, readOnlyConfig, fakeWriteTools(&writes))
	both := []string{"elc.read", "elc.write"}
	for name, c := range map[string]struct {
		g      gateway
		role   string
		scopes []string
		want   []string
	}{
		"flag off":      {off, "admin", both, nil},
		"read only":     {on, "admin", both[:1], nil},
		"unknown scope": {on, "admin", []string{"elc.read", "elc.writer"}, nil},
		"user writes":   {on, "user", both, []string{"guide", "write"}},
		"admin writes":  {on, "admin", both, []string{"admin_write", "guide", "write"}},
		"super_admin":   {on, "super_admin", both, []string{"admin_write", "guide", "write"}},
		"write only":    {on, "user", both[1:], []string{"guide", "write"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := c.g.connect(t, c.role)
			c.g.setScopes(t, s, c.scopes...)
			session := c.g.openClient(t, s)
			listed, err := session.ListTools(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]*sdk.ToolAnnotations{}
			for _, tool := range listed.Tools {
				seen[tool.Name] = tool.Annotations
			}
			if seen["whoami"] != nil != slices.Contains(c.scopes, "elc.read") {
				t.Errorf("read tools do not follow elc.read: %v", seen)
			}
			if saysReadOnly := strings.Contains(session.InitializeResult().Instructions, "chỉ đọc"); saysReadOnly != (c.want == nil) {
				t.Errorf("instructions = %q", session.InitializeResult().Instructions)
			}
			for _, tool := range []string{"guide", "write", "admin_write"} {
				want := slices.Contains(c.want, tool)
				before := writes
				result, err := callWrite(session, tool, nil)
				called := err == nil && !result.IsError
				if (seen[tool] != nil) != want || called != want {
					t.Errorf("%s: listed = %v, called = %v (%v), want %v", tool, seen[tool] != nil, called, err, want)
				}
				if !want && (err == nil || !strings.Contains(err.Error(), "unknown tool") || writes != before) {
					t.Errorf("%s: err = %v, ran = %v", tool, err, writes != before)
				}
			}
			if hints := seen["write"]; hints != nil && (hints.ReadOnlyHint || hints.DestructiveHint == nil || !*hints.DestructiveHint) {
				t.Errorf("write hints = %+v", hints)
			}
			if hints := seen["guide"]; hints != nil && !hints.ReadOnlyHint {
				t.Errorf("guide hints = %+v", hints)
			}
		})
	}
}

func TestWriteAccessIsReadOnEveryCall(t *testing.T) {
	var writes int
	g := startGatewayWith(t, writesConfig, fakeWriteTools(&writes))
	s := g.connect(t, "admin")
	g.setScopes(t, s, "elc.read", "elc.write")
	session := g.openClient(t, s)
	if result, err := callWrite(session, "admin_write", nil); err != nil || result.IsError {
		t.Fatalf("first call: %v %+v", err, result)
	}
	g.exec(t, "UPDATE users SET role = 'user' WHERE id = $1", s.userID)
	if _, err := callWrite(session, "admin_write", nil); err == nil {
		t.Error("the lost role still writes")
	}
	g.setScopes(t, s, "elc.read")
	if _, err := callWrite(session, "write", nil); err == nil {
		t.Error("the lost scope still writes")
	}
	if writes != 1 {
		t.Errorf("writes = %d, want 1", writes)
	}
}

func TestWriteToolErrorsCarryTheirCode(t *testing.T) {
	var writes int
	g := startGatewayWith(t, writesConfig, fakeWriteTools(&writes))
	s := g.connect(t, "user")
	g.setScopes(t, s, "elc.read", "elc.write")
	result, err := callWrite(g.openClient(t, s), "write", map[string]any{"fail": true})
	if err != nil || !result.IsError || textOf(result) != "CONFLICT: bản gốc đã đổi" {
		t.Fatalf("err = %v, result = %+v", err, result)
	}
	if n := g.audited(t, s, "write", "conflict"); n != 1 {
		t.Errorf("want 1 audit row, got %d", n)
	}
}
