package main

import (
	"io"
	"log"
	"net/http"
	"time"
)

// main 在本机启动模拟上游，供透传和流式响应实验使用。
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/chat/completions", streamChat)

	log.Println("mock listening on 127.0.0.1:9090")
	log.Fatal(http.ListenAndServe("127.0.0.1:9090", mux))
}

// streamChat 先刷新一条 SSE 事件，再等待客户端断开或计时器到期。
func streamChat(w http.ResponseWriter, r *http.Request) {
	// 读完客户端的 JSON。这个 mock 用固定的两段内容模拟模型生成。
	// io.Discard：一个特殊的 io.Writer，写入它的所有数据都被直接丢弃，不占内存。相当于"黑洞"。
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		http.Error(w, "could not read request", http.StatusBadRequest)
		return
	}

	// Flush 用来把已经写入的字节立即发给客户端。不等缓冲区写满、也不等 handler 函数返回。
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is unavailable", http.StatusInternalServerError)
		return
	}

	// 在写出响应体之前，告诉客户端这是一个 SSE 响应。
	w.Header().Set("Content-Type", "text/event-stream")

	// data: 是 SSE 的数据字段。末尾的空行表示这一条事件已经结束。
	first := `data: {"choices":[{"delta":{"content":"你好"}}]}` + "\n\n"

	if _, err := io.WriteString(w, first); err != nil {
		return
	}
	flusher.Flush()

	log.Println("mock 已发出首段，等待客户端断开")

	// 给手动测试留 30 秒。若提前断开，退出时停止计时器。
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()

	select {
	case <-r.Context().Done():
		// 这里观察的是 mock 自己收到的 HTTP 请求的取消信号。
		log.Printf("mock 收到上游请求取消信号: %v", r.Context().Err())
		return

	case <-timer.C:
		// 如果客户端一直在线，正常结束这次模拟响应。
		log.Println("mock 等待 30 秒结束，正常关闭流")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
		flusher.Flush()
	}
	log.Println("mock 已发出第二段和结束标记")
}
