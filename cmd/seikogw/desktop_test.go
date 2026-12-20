package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 覆盖与 WebView 共用的 Go 入口，验证 CLI 修改、热刷新和真实请求。
func TestDesktopFlow(t *testing.T) {
	tempDB(t)
	p := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-secret" {
			t.Error("上游凭证错误")
		}
		if r.URL.Path == "/v1/models" {
			w.Write([]byte(`{"data":[{"id":"demo"}]}`))
			return
		}
		w.Write([]byte(`{"usage":{"prompt_tokens":4,"completion_tokens":2}}`))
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
	t.Setenv("SEIKOGW_PROVIDER_TEST", "fake-secret")
	check(d.AddKey(1, "work", "SEIKOGW_PROVIDER_TEST", true))
	check(d.Rename(1, "local"))
	names, err := d.Models(1)
	check(err)
	if len(names) != 1 || names[0] != "demo" {
		t.Fatal(names)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	check(d.Start(1, "demo", port))
	state, err := d.State()
	check(err)
	b, _ := json.Marshal(state)
	if !state.Running || state.Providers[0].Name != "local" || strings.Contains(string(b), "fake-secret") || strings.Contains(string(b), "SEIKOGW_PROVIDER_TEST") || strings.Contains(string(b), d.AccessKey()) {
		t.Fatal("清单状态或凭证隔离错误")
	}
	send := func(key string, want int) {
		t.Helper()
		r, err := http.NewRequest("POST", "http://"+state.Address+"/v1/chat/completions", strings.NewReader(`{"model":"demo"}`))
		check(err)
		r.Header.Set("Authorization", "Bearer "+key)
		res, err := http.DefaultClient.Do(r)
		check(err)
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("状态 %d，预期 %d", res.StatusCode, want)
		}
	}
	send("invalid", 401)
	send(d.AccessKey(), 200)
	check(d.Toggle(1, 1, false))
	send(d.AccessKey(), 503)
	cli(t, "", false, "key", "enable", "1", "1")
	check(d.Reload())
	send(d.AccessKey(), 200)
	d.Stop()
	state, err = d.State()
	check(err)
	if state.Running || d.AccessKey() != "" || state.Usage.Input != 8 || state.Usage.Output != 4 {
		t.Fatal("停止或计量错误", state.Usage)
	}
}
