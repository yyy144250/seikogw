package plan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type Model struct {
	Slug       string
	Name       string `json:"display_name"`
	Visibility string
}
type Driver struct {
	Store *Store
	ID    string
}

func (d Driver) Models(ctx context.Context) ([]Model, error) {
	token, e := d.Store.access(ctx, d.ID)
	if e != nil {
		return nil, e
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", resource+"/models", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("无法连接订阅模型目录")
	}
	defer res.Body.Close()
	d.ObserveResponse(res.Header)
	if res.StatusCode != 200 {
		return nil, errors.New("订阅模型目录请求失败，请检查授权")
	}
	return models(res.Body)
}
func models(r io.Reader) ([]Model, error) {
	var catalog struct{ Models []Model }
	if json.NewDecoder(io.LimitReader(r, 8<<20)).Decode(&catalog) != nil {
		return nil, errors.New("订阅目录格式错误")
	}
	out := []Model{}
	for _, m := range catalog.Models {
		if m.Visibility == "list" && m.Slug != "" {
			out = append(out, m)
		}
	}
	return out, nil
}

// Build never accepts a configurable destination for an OAuth credential.
func (d Driver) Build(ctx context.Context, path string, data []byte, stream bool) (*http.Request, error) {
	if path != "/v1/responses" || !stream {
		return nil, errors.New("ChatGPT plan requires streaming Responses")
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil || raw == nil {
		return nil, errors.New("invalid Responses body")
	}
	for _, k := range strings.Fields("previous_response_id max_output_tokens max_tool_calls conversation background prompt multi_agent moderation") {
		if v, ok := raw[k]; ok && string(v) != "null" && string(v) != "false" {
			return nil, errors.New("unsupported plan parameter: " + k)
		}
		delete(raw, k)
	}
	for _, k := range strings.Fields("metadata prompt_cache_retention safety_identifier temperature top_logprobs top_p truncation user") {
		delete(raw, k)
	}
	var text string
	input := raw["input"]
	if len(input) > 0 && input[0] == '"' && json.Unmarshal(input, &text) == nil {
		input, _ = json.Marshal([]any{map[string]string{"role": "user", "content": text}})
	}
	var items []map[string]json.RawMessage
	if json.Unmarshal(input, &items) != nil || len(items) == 0 {
		return nil, errors.New("expected full Responses input")
	}
	for _, item := range items {
		if string(item["role"]) == "\"system\"" {
			item["role"] = json.RawMessage(`"developer"`)
		}
	}
	raw["input"], _ = json.Marshal(items)
	raw["store"] = json.RawMessage("false")
	raw["stream"] = json.RawMessage("true")
	var tools []struct{ Type string }
	if v := raw["tools"]; v != nil {
		if json.Unmarshal(v, &tools) != nil {
			return nil, errors.New("invalid tools")
		}
		for _, tool := range tools {
			switch tool.Type {
			case "namespace", "web_search":
			default:
				return nil, errors.New("unsupported plan tool; use namespaced tools")
			}
		}
	}
	body, e := json.Marshal(raw)
	if e != nil {
		return nil, errors.New("invalid Responses request")
	}
	token, e := d.Store.access(ctx, d.ID)
	if e != nil {
		return nil, e
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", resource+"/responses", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	return req, nil
}
