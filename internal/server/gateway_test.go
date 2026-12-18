package server

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// request 模拟使用虚拟 Key 的客户端，方便直接检查网关返回的状态和内容。
func request(h http.Handler) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", chatCompletionsPath, strings.NewReader(`{"model":"demo"}`))
	r.Header.Set("X-Api-Key", "client")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// 先让主上游失败，再验证备用成功和第二次请求超额。
func TestRetryAndQuota(t *testing.T) {
	for _, code := range []int{429, 500, 0} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var calls atomic.Int32
			primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if code == 0 {
					time.Sleep(250 * time.Millisecond)
					return
				}
				w.WriteHeader(code)
			}))
			defer primary.Close()
			backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Api-Key") != "" || r.Header.Get("Authorization") != "Bearer backup" || r.URL.Path != chatCompletionsPath {
					t.Error("上游凭证或路径错误")
				}
				fmt.Fprint(w, `{"usage":{"prompt_tokens":2,"completion_tokens":3}}`)
			}))
			defer backup.Close()
			h := New(config.Config{GatewayKey: "admin", Policy: config.Policy{HeaderTimeoutMS: 100, Clients: []config.Client{{Key: "client", Quota: 1}}, Targets: []config.Target{{URL: primary.URL}, {URL: backup.URL + "/v1", Key: "backup", Priority: 1, OutputPerMillion: 2}}}})
			if w := request(h); w.Code != 200 || calls.Load() != 1 {
				t.Fatal(w.Code, w.Body.String())
			}
			if request(h).Code != 429 {
				t.Fatal("应拒绝第二次请求")
			}
			r := httptest.NewRequest("GET", "/metrics", nil)
			r.Header.Set("Authorization", "Bearer admin")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			for _, s := range []string{"retries_total 1", "cost_total 0.000006", "requests_total 2"} {
				if !strings.Contains(w.Body.String(), s) {
					t.Fatal(w.Body.String())
				}
			}
		})
	}
}

// 100 个并发请求争用 7 个名额，成功数必须恰好为 7。
func TestConcurrentQuota(t *testing.T) {
	g := newGate(config.Config{Policy: config.Policy{Clients: []config.Client{{Key: "client", Quota: 7}}}})
	var n atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			r := httptest.NewRequest("POST", "/", nil)
			r.Header.Set("X-Api-Key", "client")
			if g.check(r, true) == 0 {
				n.Add(1)
			}
		})
	}
	wg.Wait()
	if n.Load() != 7 {
		t.Fatal(n.Load())
	}
}

// 模拟时间越过冷却截止点，验证只有一个恢复探测能通过。
func TestPoolRecovery(t *testing.T) {
	p := newPool(config.Config{Policy: config.Policy{Targets: []config.Target{{Model: "m", Scene: "dev", Weight: 2}, {Model: "m", Scene: "dev"}}}})
	pick := func() *target { return p.pick("m", "dev", nil) }
	if p.pick("other", "dev", nil) != nil || p.pick("m", "other", nil) != nil {
		t.Fatal("路由未隔离")
	}
	a, b := p.targets[0], p.targets[1]
	if pick() != a || pick() != b || pick() != a {
		t.Fatal("权重分配错误")
	}
	p.finish(a, 429, "10")
	for range 3 {
		p.finish(b, 500, "")
	}
	if pick() != nil {
		t.Fatal("冷却期间仍然可用")
	}
	a.until = time.Now().Add(-time.Second)
	if pick() != a || pick() != nil {
		t.Fatal("恢复探测异常")
	}
	p.finish(a, 200, "")
	if pick() != a {
		t.Fatal("未恢复")
	}
}

// 流已输出但缺失正常结束标志时，客户端只应收到错误事件，不能触发第二次调用。
func TestBrokenMessagesNoRetry(t *testing.T) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: "+`{"choices":[{"delta":{"content":"hello"}}]}`+"\n\n")
	}))
	defer s.Close()
	h := New(config.Config{Policy: config.Policy{Targets: []config.Target{{URL: s.URL}, {URL: s.URL}}}})
	r := httptest.NewRequest("POST", messagesPath, strings.NewReader(`{"model":"m","stream":true,"max_tokens":5,"messages":[{"role":"user","content":"test"}]}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if n.Load() != 1 || !strings.Contains(w.Body.String(), "event: error") || !strings.Contains(w.Body.String(), "hello") {
		t.Fatal(w.Body.String())
	}
}
