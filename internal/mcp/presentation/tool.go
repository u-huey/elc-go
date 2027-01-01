package presentation

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Tool struct {
	name  string
	allow func(role string) bool
	addTo func(server *sdk.Server)
}

func ReadOnlyTool[In, Out any](
	name, description string,
	allow func(role string) bool,
	run func(ctx context.Context, in In) (Out, error),
) Tool {
	addTo := func(server *sdk.Server) {
		sdk.AddTool(server, &sdk.Tool{
			Name:        name,
			Description: description,
			Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
		}, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, Out, error) {
			out, err := run(ctx, in)
			if err != nil {
				return nil, out, safeError(err)
			}
			return nil, out, nil
		})
	}
	return Tool{name: name, allow: allow, addTo: addTo}
}
