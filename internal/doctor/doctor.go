// Package doctor verifies a gateway through its HTTP boundaries with fixed,
// synthetic requests. The gateway implementation is supplied by the caller.
package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

type Check struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Hint   string `json:"hint,omitempty"`
}

type Factory func(http.RoundTripper) http.Handler

const (
	responses = "/v1/responses"
	chat      = "/v1/chat/completions"
	first     = `{"model":"demo","input":"ping","reasoning":{"effort":"high"},"max_output_tokens":128,"tools":[{"type":"function","name":"read_demo"}]}`
	second    = `{"model":"demo","stream":true,"input":[{"role":"user","content":"ping"},{"type":"function_call","name":"read_demo","call_id":"a","arguments":"{}"},{"type":"function_call_output","call_id":"a","output":"pong"}]}`
	toolReply = `{"choices":[{"message":{"tool_calls":[{"id":"a","type":"function","function":{"name":"read_demo","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`
)

type peer struct {
	initial                int
	paths                  []string
	effort, tool, returned bool
}

// Record what actually reached the transport, independently of gateway logs.
func (p *peer) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	p.paths = append(p.paths, req.URL.Path)
	var b struct {
		Reasoning struct{ Effort string }
		Effort    string `json:"reasoning_effort"`
		Max       int    `json:"max_tokens"`
		Limit     int    `json:"max_output_tokens"`
		Tools     []struct {
			Name     string
			Function struct{ Name string }
		}
		Messages []struct {
			Role, Content string
			ID            string `json:"tool_call_id"`
		}
		Stream bool
	}
	// Tool call messages may have null content.
	if err := json.NewDecoder(req.Body).Decode(&b); err != nil {
		return nil, err
	}
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	switch req.URL.Path {
	case responses:
		if len(p.paths) == 1 {
			p.effort = b.Reasoning.Effort == "high" && b.Limit == 128 && len(b.Tools) == 1 && b.Tools[0].Name == "read_demo"
		}
		w.WriteHeader(p.initial)
		fmt.Fprint(w, `{"object":"response","status":"completed","output":[]}`)
	case chat:
		if b.Stream {
			if n := len(b.Messages); n > 0 {
				m := b.Messages[n-1]
				p.returned = m.Role == "tool" && m.ID == "a" && m.Content == "pong"
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: "+`{"choices":[{"delta":{"content":"done"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
		} else {
			p.effort = p.effort && b.Reasoning.Effort == "" && b.Effort == "high" && b.Max == 128
			p.tool = len(b.Tools) == 1 && b.Tools[0].Function.Name == "read_demo"
			fmt.Fprint(w, toolReply)
		}
	default:
		w.WriteHeader(404)
	}
	return w.Result(), nil
}

func request(h http.Handler, body string) *httptest.ResponseRecorder {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodPost, responses, strings.NewReader(body)))
	return w
}

func Run(makeGateway Factory) []Check {
	var checks []Check
	add := func(id, name string, ok bool, hint string) {
		if ok {
			hint = ""
		}
		checks = append(checks, Check{id, name, ok, hint})
	}
	for _, code := range []int{200, 401, 405, 501} {
		p := &peer{initial: code}
		gateway := makeGateway(p)
		w := request(gateway, first)
		if code == 200 || code == 401 {
			name := "原生请求保留参数"
			if code == 401 {
				name = "授权失败时不换协议"
			}
			add(fmt.Sprint(code), name, w.Code == code && p.effort && strings.Join(p.paths, ",") == responses, "检查原生转发与重试条件")
			continue
		}
		pair := responses + "," + chat
		ok := w.Code == 200 && p.effort && p.tool && strings.Join(p.paths, ",") == pair
		add(fmt.Sprint(code), fmt.Sprintf("%d 回退保留 high、工具与上限", code), ok, "检查 Responses 转 Chat 的字段映射")
		if code != 405 {
			continue
		}
		var result struct {
			Output []struct {
				Type, Name, Arguments string
				ID                    string `json:"call_id"`
			}
		}
		tool := json.Unmarshal(w.Body.Bytes(), &result) == nil && len(result.Output) == 1
		if tool {
			v := result.Output[0]
			tool = v.Type == "function_call" && v.Name == "read_demo" && v.ID == "a" && v.Arguments == "{}"
		}
		next := request(gateway, second)
		add("tool", "两轮工具调用与结果回传", tool && p.returned && strings.Join(p.paths, ",") == pair+","+pair, "检查调用编号、工具定义和结果关联")
		add("stream", "流式文本和完成事件", next.Code == 200 && completed(next.Body), "检查 Chat 结束标记和 Responses 完成事件")
	}
	return checks
}

func completed(body io.Reader) bool {
	data, err := io.ReadAll(body)
	if err != nil {
		return false
	}
	text := ""
	done := 0
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		var event struct{ Type, Delta string }
		if json.Unmarshal([]byte(line[5:]), &event) != nil {
			return false
		}
		switch event.Type {
		case "response.output_text.delta":
			text += event.Delta
		case "response.completed":
			if text != "done" {
				return false
			}
			done++
		case "response.failed", "response.incomplete", "error":
			return false
		}
	}
	return done == 1 && text == "done"
}
