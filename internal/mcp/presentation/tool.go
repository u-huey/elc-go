package presentation

import (
	"context"
	"slices"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	oauthdomain "github.com/u-huey/elc-go/internal/oauth/domain"
)

type Tool struct {
	name  string
	scope string
	allow func(role string) bool
	addTo func(server *sdk.Server)
}

type ChangeRef struct {
	EntityType string
	EntityID   string
	ChangeID   string
}

func (t Tool) allows(caller oauthdomain.Identity) bool {
	return slices.Contains(caller.Scopes, t.scope) && t.allow(caller.Role)
}

func withoutWrites(tools []Tool) []Tool {
	return slices.DeleteFunc(slices.Clone(tools), func(t Tool) bool { return t.scope == oauthdomain.WriteScope })
}

func ReadOnlyTool[In, Out any](
	name, description string,
	allow func(role string) bool,
	run func(ctx context.Context, in In) (Out, error),
) Tool {
	plain := func(err error) error { return safeError(err) }
	return Tool{name: name, scope: oauthdomain.ReadScope, allow: allow,
		addTo: adder(name, description, readOnlyHints(), plain, run)}
}

func WriteGuideTool[In, Out any](
	name, description string,
	allow func(role string) bool,
	run func(ctx context.Context, in In) (Out, error),
) Tool {
	return Tool{name: name, scope: oauthdomain.WriteScope, allow: allow,
		addTo: adder(name, description, readOnlyHints(), withCode, run)}
}

func WriteTool[In, Out any](
	name, description string,
	allow func(role string) bool,
	run func(ctx context.Context, in In) (Out, ChangeRef, error),
) Tool {
	hints := &sdk.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}
	return Tool{name: name, scope: oauthdomain.WriteScope, allow: allow,
		addTo: adder(name, description, hints, withCode, func(ctx context.Context, in In) (Out, error) {
			out, _, err := run(ctx, in)
			return out, err
		})}
}

func readOnlyHints() *sdk.ToolAnnotations {
	return &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}
}

func adder[In, Out any](
	name, description string,
	hints *sdk.ToolAnnotations,
	present func(error) error,
	run func(ctx context.Context, in In) (Out, error),
) func(server *sdk.Server) {
	return func(server *sdk.Server) {
		sdk.AddTool(server, &sdk.Tool{Name: name, Description: description, Annotations: hints},
			func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
				out, err := run(ctx, in)
				if err != nil {
					return nil, out, present(err)
				}
				return nil, out, nil
			})
	}
}
