package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/config"
)

// TestChatProxyCancelsUpstreamOnDisconnect 验证客户端关闭响应体后，上游请求会被取消。
func TestChatProxyCancelsUpstreamOnDisconnect(t *testing.T) {
	const first = "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n"

	// 只有 mock 观察到自己的请求被取消，才关闭这个 channel。
	upstreamCanceled := make(chan struct{})
	// 测试失败时，也能让等待中的 mock 退出，避免清理卡住。
	stop := make(chan struct{})

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, first)
		w.(http.Flusher).Flush()

		// 发完首段后保持流打开，等待网关取消这条上游请求。
		select {
		case <-r.Context().Done():
			close(upstreamCanceled)
		case <-stop:
		}
	}))
	defer upstream.Close()

	gateway := httptest.NewServer(New(config.Config{UpstreamURL: upstream.URL}))
	defer gateway.Close()
	defer close(stop)

	// 给整次客户端请求设一个失败上限，避免测试无限等待。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, gateway.URL+chatCompletionsPath,
		strings.NewReader(`{"model":"mock","stream":true}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := gateway.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	// 先确认客户端已经收到首段，断开发生在流式响应过程中。
	got := make([]byte, len(first))
	if _, err := io.ReadFull(res.Body, got); err != nil || string(got) != first {
		t.Fatalf("首段内容 = %q，读取错误 = %v", got, err)
	}

	// 模拟 Ctrl+C：客户端还有内容没读完，就关闭了响应体。
	if err := res.Body.Close(); err != nil {
		t.Fatal(err)
	}

	// 等 mock 确认取消，并排除由测试超时触发的取消。
	select {
	case <-upstreamCanceled:
		if ctx.Err() != nil {
			t.Fatal("直到客户端请求超时才观察到上游取消")
		}
	case <-ctx.Done():
		t.Fatal("客户端关闭响应体后，上游没有及时收到取消")
	}
}

// TestChatProxyDeliversFirstEventBeforeCompletion 验证上游结束前客户端能收到第一条 SSE 事件。
func TestChatProxyDeliversFirstEventBeforeCompletion(t *testing.T) {
	const first = "data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n"
	const last = "data: [DONE]\n\n"

	// 等测试代码发出放行信号，mock 才能结束响应。
	allowFinish := make(chan struct{})
	// 即使测试提前失败，也让 mock 有机会退出等待。
	stop := make(chan struct{})

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")

		// 先发完整的第一条 SSE 事件，再立即刷新。
		io.WriteString(w, first)
		w.(http.Flusher).Flush()

		select {
		case <-allowFinish:
			io.WriteString(w, last)
		case <-r.Context().Done():
		case <-stop:
		}
	}))
	defer upstream.Close()

	// 这次让网关也监听一个临时端口，用真实 HTTP 连接观察刷新。
	gateway := httptest.NewServer(New(config.Config{UpstreamURL: upstream.URL}))
	defer gateway.Close()
	defer close(stop)

	client := gateway.Client()
	client.Timeout = 5 * time.Second

	res, err := client.Post(
		gateway.URL+chatCompletionsPath,
		"application/json",
		strings.NewReader(`{"model":"mock","stream":true}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	// 在 mock 仍等待放行时，客户端必须能读到完整的首段。
	got := make([]byte, len(first))
	if _, err := io.ReadFull(res.Body, got); err != nil {
		t.Fatalf("读取首段失败: %v", err)
	}
	if string(got) != first {
		t.Fatalf("首段内容不符: %q", got)
	}

	// 首段已到达，现在允许 mock 发送结束标记。
	close(allowFinish)

	rest, err := io.ReadAll(res.Body)
	if err != nil || string(rest) != last {
		t.Fatalf("结束事件 = %q，读取错误 = %v", rest, err)
	}
}

// TestChatProxyRejectsInvalidGateWayKey 验证错误的网关 Key 会得到 401，并且请求不会到达上游。
func TestChatProxyRejectsInvalidGateWayKey(t *testing.T) {
	// 启动一个本地 mock。只要收到请求，就说明鉴权没有挡住它。
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("upstream should not be called")
		w.WriteHeader(http.StatusOK)
	}))

	defer upstream.Close()

	gateway := New(config.Config{
		GatewayKey:  "mock-gateway-key",
		UpstreamURL: upstream.URL,
	})

	// 构造 curl 原本会发给网关的请求，故意带错 Key。
	req := httptest.NewRequest(http.MethodPost, chatCompletionsPath, nil)
	req.Header.Set("Authorization", "Bearer wrong-key")

	// 调用网关 handler，用 recorder 记录它写出的状态码和响应。
	res := httptest.NewRecorder()
	gateway.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("期望收到 401，实际收到 %d，响应体：%s", res.Code, res.Body.String())
	}
}
