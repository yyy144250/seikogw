package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/yyy144250/seikogw/internal/protocol"
)

// TestOpenAISDKCallsMockUpstream 验证转换后的请求能经 SDK 发给本地 mock，且回复能转换回来。
func TestOpenAISDKCallsMockUpstream(t *testing.T) {
	// 启动一个本地 HTTPS mock，模拟 OpenAI 上游。
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != chatCompletionsPath {
			t.Errorf("上游收到的请求是 %s %s", r.Method, r.URL.Path)
		}

		// SDK 应该把测试用的上游 Key 写进 Authorization。
		if r.Header.Get("Authorization") != "Bearer mock-upstream-key" {
			t.Error("上游没有收到预期的 Key")
		}

		// 检查真正发过来的 JSON，确认 system 已经移进 messages。
		var body struct {
			Messages []protocol.TextMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("读取上游请求 JSON: %v", err)
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if len(body.Messages) != 2 || body.Messages[0].Role != "system" {
			t.Errorf("上游收到的 messages = %+v", body.Messages)
		}

		// 返回普通的 Chat Completions JSON，给 SDK 解码。
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
            "id": "chatcmpl-mock",
            "object": "chat.completion",
            "created": 1,
            "model": "mock",
			"usage": {
				"prompt_tokens": 12,
				"completion_tokens": 6,
				"total_tokens": 18
			},
            "choices": [{
                "index": 0,
                "message": {"role": "assistant", "content": "你好，我是 mock"},
                "finish_reason": "stop"
            }]
        }`)
	}))
	defer upstream.Close()

	// BaseURL 写到 /v1/，SDK 会自己拼上 chat/completions。
	// upstream.Client() 已配置为信任这个测试服务器的证书。
	client := openai.NewClient(
		option.WithBaseURL(upstream.URL+"/v1/"),
		option.WithHTTPClient(upstream.Client()),
		option.WithAPIKey("mock-upstream-key"),
		option.WithMaxRetries(0),
	)

	// 复用你已经写好的转换函数生成 SDK 参数。
	params, err := protocol.ToOpenAITextRequest(protocol.AnthropicTextRequest{
		Model:     "mock",
		System:    "请用中文回答",
		Messages:  []protocol.TextMessage{{Role: "user", Content: "你好"}},
		MaxTokens: 100,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 这一行才真正发出 HTTP 请求，并把响应解码成 SDK 类型。
	completion, err := client.Chat.Completions.New(ctx, params)
	if err != nil {
		t.Fatal(err)
	}

	reply, err := protocol.ToAnthropicTextResponse(completion)
	if err != nil {
		t.Fatal(err)
	}

	if len(completion.Choices) != 1 {
		t.Fatalf("期望一条回复，收到 %d 条", len(completion.Choices))
	}
	if got := completion.Choices[0].Message.Content; got != "你好，我是 mock" {
		t.Fatalf("回复内容 = %q", got)
	}

	if len(reply.Content) != 1 || reply.Content[0].Text != "你好，我是 mock" {
		t.Fatalf("转换后的内容 = %+v", reply.Content)
	}

	if reply.StopReason != "end_turn" {
		t.Fatalf("转换后的停止原因 = %q", reply.StopReason)
	}

	if reply.Usage.InputTokens != 12 || reply.Usage.OutputTokens != 6 {
		t.Fatalf("转换后的用量 = %+v", reply.Usage)
	}
}
