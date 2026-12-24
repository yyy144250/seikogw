package plan

// driver.go 用订阅凭证构造出站请求，限制官方地址，并拒绝不支持的工具和续接方式。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/yyy144250/seikogw/internal/catalog"
	"io"
	"net/http"
	"strings"
)

type Model struct {
	Meta       catalog.Metadata `json:"-"`
	Slug       string           // 订阅侧模型 ID
	Name       string           `json:"display_name"` // 展示名
	Visibility string           // 为 list 时才对用户可见
}
type Driver struct {
	Store *Store // 订阅凭证存储
	ID    string // 当前使用的本地注册 ID
}

var catalogUnauthorized = errors.New("订阅模型目录 HTTP 401")

// Models 用当前订阅凭证读取可见模型目录。
func (d Driver) Models(ctx context.Context) ([]Model, error) {
	token, e := d.Store.access(ctx, d.ID)
	if e != nil {
		return nil, e
	}
	list, e := d.fetchModels(ctx, token)
	if !errors.Is(e, catalogUnauthorized) {
		return list, e
	}
	fresh, err := d.Store.accessAfter(ctx, d.ID, token)
	if errors.Is(err, denied) || fresh == token {
		return nil, catalogUnauthorized
	}
	if err != nil {
		return nil, err
	}
	return d.fetchModels(ctx, fresh)
}

func (d Driver) fetchModels(ctx context.Context, token string) ([]Model, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", resource+"/models", nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, e := client.Do(req)
	if e != nil {
		if errors.Is(e, context.DeadlineExceeded) {
			return nil, errors.New("订阅模型目录请求超时")
		}
		return nil, errors.New("无法连接订阅模型目录")
	}
	defer res.Body.Close()
	d.ObserveResponse(res.Header)
	if res.StatusCode == http.StatusUnauthorized {
		return nil, catalogUnauthorized
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("订阅模型目录 HTTP %d", res.StatusCode)
	}
	return models(res.Body)
}
func (m *Model) UnmarshalJSON(data []byte) error {
	type wire Model
	if e := json.Unmarshal(data, (*wire)(m)); e != nil {
		return e
	}
	m.Meta = catalog.Decode(data)
	return nil
}
func models(r io.Reader) ([]Model, error) {
	var catalog struct{ Models []Model }
	const limit = 8 << 20
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, &catalog) != nil || catalog.Models == nil {
		return nil, errors.New("订阅目录格式错误")
	}
	out := []Model{}
	for _, m := range catalog.Models {
		if m.Visibility == "" || strings.TrimSpace(m.Slug) == "" {
			return nil, errors.New("订阅目录格式错误")
		}
		if m.Visibility == "list" {
			out = append(out, m)
		}
	}
	return out, nil
}

// Build 用订阅凭证构造出站请求。OAuth 凭证只能发往官方地址，不接受可配置的目标 URL。
func (d Driver) Build(ctx context.Context, path string, data []byte, stream bool) (*http.Request, error) {
	if path != "/v1/responses" || !stream {
		return nil, errors.New("ChatGPT plan requires streaming Responses")
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil || raw == nil {
		return nil, errors.New("invalid Responses body")
	}
	// 这些参数会改变会话续接或后台执行方式，订阅接口不支持，带值就拒绝。
	for _, k := range strings.Fields("previous_response_id max_output_tokens max_tool_calls conversation background prompt multi_agent moderation") {
		if v, ok := raw[k]; ok && string(v) != "null" && string(v) != "false" {
			return nil, errors.New("unsupported plan parameter: " + k)
		}
		delete(raw, k)
	}
	// 这些字段订阅接口不认识，直接丢掉，避免上游因未知字段拒绝请求。
	for _, k := range strings.Fields("metadata prompt_cache_retention safety_identifier temperature top_logprobs top_p truncation user") {
		delete(raw, k)
	}
	var text string
	input := raw["input"]
	// 订阅接口要求 input 是消息数组。纯字符串要先包成一条用户消息。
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
