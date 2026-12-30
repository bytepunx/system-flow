package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/guard"
)

// Judge decides on a call of the tool named tool with args, its arguments as
// the request gives them, before the tool runs (ADR-0413): why it is refused,
// "" when it is not, or an error when it cannot tell, which leaves the caller
// the reads every sub-agent has, guard.MCPReads, and refuses the rest.
type Judge func(tool string, args json.RawMessage) (refusal string, err error)

const (
	// toolsCall is the protocol's method that calls a tool.
	toolsCall = "tools/call"
	// permissionPrompt is the tool a harness calls itself for its agent's
	// writes, which no role file lists and which asks the operator: no Judge
	// decides on it (ADR-0413 § 3).
	permissionPrompt = "permission_prompt"
)

// judged has judge decide on each tool call before the tool runs, and
// answers a call it refuses with the refusal as a tool error, so that the
// tool never runs. Every other method passes, as does every call while judge
// is nil. A call whose tool it cannot read is refused.
func judged(judge Judge) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		if judge == nil {
			return next
		}
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != toolsCall {
				return next(ctx, method, req)
			}
			params, ok := req.GetParams().(*mcp.CallToolParamsRaw)
			if !ok || params == nil {
				return refusedCall("the call is refused: flai could not read which tool it calls, so it cannot judge it for this run (ADR-0413)"), nil
			}
			if params.Name == permissionPrompt {
				return next(ctx, method, req)
			}
			why, err := judge(params.Name, params.Arguments)
			if err != nil && !slices.Contains(guard.MCPReads, params.Name) {
				why = fmt.Sprintf("%s is refused: flai could not judge the call for this run, and leaves it only the reads until it can (ADR-0413): %v", params.Name, err)
			}
			if why != "" {
				return refusedCall(why), nil
			}
			return next(ctx, method, req)
		}
	}
}

// refusedCall is the tool error that says why a call is refused.
func refusedCall(why string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: why}}}
}
