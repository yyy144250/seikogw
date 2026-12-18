package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
)

// mockChatMessage 表示模拟上游收到的纯文本消息。
// 用于检查网关实际发送的 JSON 是否符合 OpenAI 消息格式。
type mockChatMessage struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

// TestMessagesRouteTranslatesText 验证网关入口能鉴权、调用 OpenAI 上游并返回 Anthropic 文本响应。
func TestMessagesRouteTranslatesText(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("上游收到 %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer mock-upstream-key" {
			t.Error("上游没有收到预期的 Key")
		}

		// 检查 网关实际发出的请求，尤其是系统指令和输出上限的映射。
		var body struct {
			Model               string                 `json:"model"`
			Messages            []mockChatMessage `json:"messages"`
			MaxCompletionTokens int                    `json:"max_completion_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("读取上游请求 JSON: %v", err)
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if body.Model != "mock" || body.MaxCompletionTokens != 100 ||
			len(body.Messages) != 2 ||
			body.Messages[0] != (mockChatMessage{Role: "system", Content: "请用中文回答"}) ||
			body.Messages[1] != (mockChatMessage{Role: "user", Content: "你好"}) {
			t.Errorf("上游请求转换结果不符：%+v", body)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"id":"chatcmpl-mock",
			"object":"chat.completion",
			"created":1,
			"model":"mock",
			"choices":[{
				"index":0,
				"message":{"role":"assistant","content":"来自 mock 的回答"},
				"finish_reason":"stop"
			}],
			"usage":{"prompt_tokens":12,"completion_tokens":6,"total_tokens":18}
		}`)
	}))
	defer upstream.Close()

	gateway := New(config.Config{
		GatewayKey:  "mock-gateway-key",
		UpstreamURL: upstream.URL,
		UpstreamKey: "mock-upstream-key",
	})
	// 从真实路由入口发起请求，让网关校验入站 Key，再由 HTTP 客户端调用本地 mock。
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(`{
		"model":"mock",
		"system":"请用中文回答",
		"max_tokens":100,
		"messages":[{"role":"user","content":"你好"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-gateway-key")
	res := httptest.NewRecorder()
	gateway.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("期待 200，收到 %d：%s", res.Code, res.Body.String())
	}

	// 从客户端角度检查最终返回的文本块、停止原因和用量。
	var reply struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(res.Body).Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if reply.StopReason != "end_turn" || len(reply.Content) != 1 ||
		reply.Content[0].Type != "text" || reply.Content[0].Text != "来自 mock 的回答" ||
		reply.Usage.InputTokens != 12 || reply.Usage.OutputTokens != 6 {
		t.Fatalf("响应转换结果不符：%+v", reply)
	}
}
