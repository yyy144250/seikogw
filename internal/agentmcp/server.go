// Package agentmcp adapts the desktop's fixed report vocabulary to local stdio.
package agentmcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yyy144250/seikogw/internal/agentdata"
)

type query struct {
	Tool string `json:"tool"`
	Ref  string `json:"ref,omitempty"`
}

type callFunc func(context.Context, query) (json.RawMessage, error)

type operation struct {
	name, description, prefix string
}

const contextChanges = " Optional adjacent_json_changes compares consecutive requests with the same measurement version and known, non-overlapping timing. Changes use signed bytes. part and part_bytes identify the component with the largest change in that direction, omitted on ties." +
	" Optional advice lists read-only suggested_action and hits for a repeated result, JSON spikes or a recurring large part. Spike trend is sustained when both immediately following requests retain at least half the total size increase, reverted if either drops below, otherwise uncertain. check_measurement_gap marks a break in comparisons. The growing part may change. Keep repeated result bytes separate from JSON totals."

var tools = []operation{
	{"today_usage", "Local midnight through now, persisted gateway outlet only. Missing token or cost values mean unknown or withheld. Cached tokens are included in input. Estimated USD covers priced requests only.", ""},
	{"today_sessions", "Top five sessions by reported tokens today. today_context reports today's measured inbound JSON bytes by part, with peak and latest measured request sizes. Missing byte counts are unknown. Optional today_optimization uses today's evidence only. Use ref with session_review on this connection. A fresh list replaces previous session refs." + contextChanges, ""},
	{"session_review", "Entire session across days at the today_sessions snapshot. session_context and optional session_optimization cover this full window. JSON totals and parts cover measured requests only, including legacy measurements. Peak and latest sizes are per request. Keep repeated result bytes, tokens and cache fractions separate. No proof of tool execution or savings." + contextChanges, "s_"},
	{"recent_failures", "Latest 12 failed or limited gateway requests within 24 hours, excluding cancellations. Line numbers group this sample only and cannot establish failure rates or trends. Replaces previous failure refs.", ""},
	{"failure_progress", "Check the original session at the recent_failures snapshot. Only subsequent ordinary calls show conversation activity. Auxiliary or overlapping work cannot confirm continuation. Missing evidence does not prove a stop.", "f_"},
}

var refPattern = regexp.MustCompile("^[sf]_[A-Z2-7]{26}$")

func (q query) valid() bool {
	for _, op := range tools {
		if q.Tool == op.name {
			if op.prefix == "" {
				return q.Ref == ""
			}
			return refPattern.MatchString(q.Ref) && q.Ref[:2] == op.prefix
		}
	}
	return false
}

// Match the exact, deliberately small argument grammar. Reject extra fields,
// duplicate keys, case variants and null rather than silently discarding them.
var emptyArgs = regexp.MustCompile(`^\{\s*\}$`)
var refArgs = regexp.MustCompile(`^\{\s*"ref"\s*:\s*"([sf]_[A-Z2-7]{26})"\s*\}$`)

func (op operation) parse(raw json.RawMessage) (query, bool) {
	q := query{Tool: op.name}
	if op.prefix == "" {
		return q, len(raw) == 0 || emptyArgs.Match(raw)
	}
	m := refArgs.FindSubmatch(raw)
	if m == nil {
		return q, false
	}
	q.Ref = string(m[1])
	return q, q.valid()
}

func problem(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

func newServer(call callFunc) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "seikogw", Version: "1.0.0"}, &mcp.ServerOptions{Logger: slog.New(slog.DiscardHandler)})
	for _, op := range tools {
		props := map[string]any{}
		schema := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
		if op.prefix != "" {
			props["ref"] = map[string]any{"type": "string", "pattern": "^" + op.prefix + "[A-Z2-7]{26}$"}
			schema["required"] = []string{"ref"}
		}
		tool := &mcp.Tool{Name: op.name, Description: op.description, InputSchema: schema, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}
		s.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q, ok := op.parse(req.Params.Arguments)
			if !ok {
				return problem("Invalid arguments. Use the listed input schema."), nil
			}
			report, err := call(ctx, q)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if errors.Is(err, agentdata.ErrReference) {
				return problem("Reference expired. Refresh the corresponding list on this connection."), nil
			}
			if err != nil || !json.Valid(report) {
				return problem("Report unavailable. Check SeikoGW Agent access and reconnect."), nil
			}
			return &mcp.CallToolResult{StructuredContent: report, Content: []mcp.Content{&mcp.TextContent{Text: string(report)}}}, nil
		})
	}
	return s
}

func runStdio(ctx context.Context, call callFunc) error {
	return newServer(call).Run(ctx, &mcp.StdioTransport{MaxLineLength: 64 << 10})
}
