package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/store"
)

// 用真实 HTTP 和临时数据库串起桌面配置、转发、预算和关停后的报告。
func TestDesktopProduct(t *testing.T) {
	tempDB(t)
	p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Model string }
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != "real" {
			t.Error("上游模型映射错误")
		}
		fmt.Fprint(w, `{"usage":{"prompt_tokens":100,"completion_tokens":15,"prompt_tokens_details":{"cached_tokens":80},"completion_tokens_details":{"reasoning_tokens":5}}}`)
	}))
	defer p.Close()
	d := new(Desktop)
	defer d.Stop()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(d.Add("demo", p.URL))
	check(d.SaveRoute(store.Route{Provider: 1, Alias: "coding", Model: "real", Weight: 1, Input: 2, Cache: 1, Output: 4}))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	port := l.Addr().(*net.TCPAddr).Port
	check(l.Close())
	check(d.Start(-1, "", port))
	state, err := d.State()
	check(err)
	check(d.Task("demo", 3, 1))
	for i, want := range []int{200, 200, 200, 429} {
		body := fmt.Sprintf(`{"model":"coding","messages":[{"role":"assistant","tool_calls":[{"id":"call%[1]d","type":"function","function":{"name":"Read","arguments":"secret"}}]},{"role":"tool","tool_call_id":"call%[1]d","content":"secret"}]}`, i)
		r, err := http.NewRequest("POST", "http://"+state.Address+"/v1/chat/completions", strings.NewReader(body))
		check(err)
		r.Header.Set("Authorization", "Bearer "+d.AccessKey())
		r.Header.Set("X-Seiko-Session", "fake")
		res, err := http.DefaultClient.Do(r)
		check(err)
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("请求 %d 返回 %d，期望 %d", i, res.StatusCode, want)
		}
		time.Sleep(2 * time.Millisecond)
	}
	d.Stop()
	rows, err := d.History()
	check(err)
	data, err := json.Marshal(rows)
	check(err)
	if strings.Contains(string(data), "secret") {
		t.Fatal("历史记录泄露工具正文")
	}
	if len(rows) != 4 || rows[0].Status != 429 || rows[1].Alert == "" || rows[1].Cost != 0.00018 || rows[1].Task.ID == "" {
		t.Fatalf("报告不符合预期 %s", data)
	}
}
