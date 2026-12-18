package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/yyy144250/seikogw/internal/config"
)

// TestAnthropicSDKThroughGateway 验证官方客户端能通过真实路由读取普通回复和工具调用流。
func TestAnthropicSDKThroughGateway(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer upstream-key" {
			t.Error("上游路径或凭证错误")
		}
		if string(request["stream"]) != "true" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"id":"reply-1","model":"demo","choices":[{"message":{"content":"你好"},"finish_reason":"stop"}],"usage":{"prompt_tokens":2,"completion_tokens":1}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, data := range []string{
			`{"id":"reply-2","model":"demo","choices":[{"delta":{"tool_calls":[{"index":0,"id":"call-1","function":{"name":"lookup","arguments":"{\"id\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"9007199254740993}"}}]},"finish_reason":"tool_calls"}]}`,
			`{"choices":[],"usage":{"prompt_tokens":2,"completion_tokens":3}}`,
			`[DONE]`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()
		}
	}))
	defer upstream.Close()
	gateway := httptest.NewServer(New(config.Config{GatewayKey: "client-key", UpstreamURL: upstream.URL, UpstreamKey: "upstream-key"}))
	defer gateway.Close()
	client := anthropic.NewClient(option.WithBaseURL(gateway.URL), option.WithAPIKey("client-key"), option.WithMaxRetries(0))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	params := anthropic.MessageNewParams{Model: "demo", MaxTokens: 32, Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("你好"))}}
	reply, err := client.Messages.New(ctx, params)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Content) != 1 || reply.Content[0].Text != "你好" || reply.StopReason != "end_turn" {
		t.Fatalf("普通回复不符：%+v", reply)
	}
	stream := client.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	var accumulated anthropic.Message
	for stream.Next() {
		if err := accumulated.Accumulate(stream.Current()); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatal(err)
	}
	if len(accumulated.Content) != 1 || string(accumulated.Content[0].Input) != `{"id":9007199254740993}` || accumulated.StopReason != "tool_use" || accumulated.Usage.OutputTokens != 3 {
		t.Fatalf("工具流回复不符：%+v", accumulated)
	}
}
