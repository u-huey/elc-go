//go:build integration

package presentation_test

import (
	"context"
	"testing"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/mcp/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type refInput struct {
	EntityID string `json:"entity_id"`
	Fail     bool   `json:"fail,omitempty"`
}

func TestAuditNamesTheChange(t *testing.T) {
	const entity, change = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	g := startGatewayWith(t, writesConfig, append(fakeTools(), presentation.WriteTool("write", "Ghi", authdomain.CanWriteContent,
		func(_ context.Context, in refInput) (whoami, presentation.ChangeRef, error) {
			ref := presentation.ChangeRef{EntityType: "news", EntityID: in.EntityID, ChangeID: change}
			if in.Fail {
				return whoami{}, ref, apperr.NewConflictError("bản gốc đã đổi")
			}
			return whoami{}, ref, nil
		})))
	for name, c := range map[string]struct {
		tool string
		args map[string]any
		want string
	}{
		"ok":           {"write", map[string]any{"entity_id": entity}, "ok news " + entity + " " + change},
		"failed":       {"write", map[string]any{"entity_id": entity, "fail": true}, "conflict news " + entity + " " + change},
		"malformed id": {"write", map[string]any{"entity_id": "0900000001"}, "ok news - " + change},
		"urn id":       {"write", map[string]any{"entity_id": "urn:uuid:" + entity}, "ok news - " + change},
		"bad input":    {"write", map[string]any{"entity_id": 1}, "invalid_request - - -"},
		"read tool":    {"whoami", nil, "ok - - -"},
	} {
		t.Run(name, func(t *testing.T) {
			s := g.connect(t, "user")
			g.setScopes(t, s, "elc.read", "elc.write")
			if _, err := callWrite(g.openClient(t, s), c.tool, c.args); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := g.pool.QueryRow(context.Background(), `SELECT concat_ws(' ', outcome, COALESCE(entity_type, '-'),
				COALESCE(entity_id::text, '-'), COALESCE(change_id::text, '-'))
				FROM mcp_audit WHERE grant_id = $1 AND action = $2`, s.grantID, c.tool).Scan(&got); err != nil || got != c.want {
				t.Errorf("audit = %q, err = %v, want %q", got, err, c.want)
			}
		})
	}
}
