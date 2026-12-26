package agentmcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestDiscoveryAndCalls(t *testing.T) {
	server, client := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- newServer(func(ctx context.Context, q query) (json.RawMessage, error) {
			if q.Tool != "today_usage" {
				return nil, errors.New("secret")
			}
			return json.RawMessage(`{"requests":7}`), nil
		}).Run(ctx, server)
	}()
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, client, nil)
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 5 {
		t.Fatal(list, err)
	}
	fields := map[string]string{"today_sessions": "today_context", "session_review": "session_context"}
	for _, tool := range list.Tools {
		if !tool.Annotations.ReadOnlyHint || *tool.Annotations.OpenWorldHint {
			t.Fatal(tool)
		}
		if field, ok := fields[tool.Name]; ok {
			if !strings.Contains(tool.Description, field) || !strings.Contains(tool.Description, "adjacent_json_changes") ||
				!strings.Contains(tool.Description, "advice") || !strings.Contains(tool.Description, "suggested_action") {
				t.Fatal(tool.Description)
			}
			delete(fields, tool.Name)
		}
	}
	if len(fields) != 0 {
		t.Fatal(fields)
	}
	result, err := c.CallTool(ctx, &mcp.CallToolParams{Name: "today_usage", Arguments: map[string]any{}})
	if err != nil || result.IsError || result.StructuredContent == nil || result.Content[0].(*mcp.TextContent).Text != `{"requests":7}` {
		t.Fatal(result, err)
	}
	for _, call := range []mcp.CallToolParams{
		{Name: "today_usage", Arguments: map[string]any{"sql": "secret"}},
		{Name: "today_sessions"}, {Name: "failure_progress", Arguments: map[string]any{"ref": "secret"}},
	} {
		result, err = c.CallTool(ctx, &call)
		if err != nil || !result.IsError || strings.Contains(result.Content[0].(*mcp.TextContent).Text, "secret") {
			t.Fatal(result, err)
		}
	}
	if err = c.Close(); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
}

func TestOnlyReference(t *testing.T) {
	if _, ok := tools[1].parse([]byte(`{"include_ids":true}`)); ok {
		t.Fatal("accepted extra arguments")
	}
	ref := "s_" + strings.Repeat("A", 26)
	for _, raw := range []string{`{}`, `null`, `{"Ref":"` + ref + `"}`, `{"ref":"` + ref + `","ref":"` + ref + `"}`, `{"ref":"` + ref + `","path":"."}`} {
		if _, ok := tools[2].parse([]byte(raw)); ok {
			t.Fatal(raw)
		}
	}
	if _, ok := tools[2].parse([]byte(`{ "ref": "` + ref + `" }`)); !ok {
		t.Fatal("reference rejected")
	}
}
