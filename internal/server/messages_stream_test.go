package server

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/config"
)

// TestMessagesFirstText 用两条真实的本地 HTTP 连接，验证协议转换后仍能边生成边显示。
func TestMessagesFirstText(t *testing.T) {
	// 这个通道只传递一个信号。客户端看到“你”后，才允许上游发送“好”。
	next := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "text/event-stream")
		// 两行 data 共同组成一份 JSON。最后的空行标志着第一条事件结束。
		io.WriteString(w, "data: {\"choices\":[\r\ndata: {\"delta\":{\"content\":\"你\"}}]}\r\n\r\n")
		w.(http.Flusher).Flush()
		select {
		case <-next:
			io.WriteString(w, "data: "+`{"choices":[{"delta":{"content":"好"},"finish_reason":"stop"}]}`+"\n\n")
			io.WriteString(w, "data: [DONE]\n\n")
		case <-r.Context().Done():
			// 测试提前结束时，客户端断开连接，上游也要退出等待。
		}
	}))
	defer upstream.Close()
	gateway := httptest.NewServer(New(config.Config{UpstreamURL: upstream.URL}))
	defer gateway.Close()
	client := gateway.Client()
	client.Timeout = 5 * time.Second
	body := `{"model":"demo","stream":true,"max_tokens":16,"messages":[{"role":"user","content":"打个招呼"}]}`
	res, err := client.Post(gateway.URL+messagesPath, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	// 只在读完一个事件的空行后才放行，避免把“收到部分字节”误判成“客户端可显示”。
	reader := bufio.NewReader(res.Body)
	for _, want := range []string{"message_start", "content_block_start", "content_block_delta", "content_block_delta", "content_block_stop", "message_delta", "message_stop"} {
		event, err := reader.ReadString('\n')
		if err != nil || event != "event: "+want+"\n" {
			t.Fatalf("期待 %s，收到 %q，读取错误 %v", want, event, err)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		var msg struct {
			Type  string
			Delta struct{ Text string }
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &msg); err != nil || msg.Type != want {
			t.Fatalf("事件内容错误 %q", line)
		}
		if blank, err := reader.ReadString('\n'); err != nil || blank != "\n" {
			t.Fatal("缺少事件结束空行")
		}
		t.Logf("客户端收到 %-20s %s", want, msg.Delta.Text)
		if want == "content_block_delta" {
			select {
			case <-next:
				if msg.Delta.Text != "好" {
					t.Fatal("第二段应为好")
				}
			default:
				if msg.Delta.Text != "你" {
					t.Fatal("第一段应为你")
				}
				t.Log("客户端已读到第一段，允许上游继续")
				close(next)
			}
		}
	}
}
