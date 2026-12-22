package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// 从实际写出的临时配置取出 URL 和令牌，模拟桌面端沿用旧会话的模型名。
func TestCodexAppForward(t *testing.T) {
	tempDB(t)
	t.Setenv("CODEX_HOME", t.TempDir())
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Model string }
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Model != "hy4-flash" && req.Model != "hy4" {
			t.Error("wrong upstream model")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"model":"hy4-flash"}`))
	}))
	defer upstream.Close()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := new(Desktop)
	defer d.Stop()
	check(d.Add("demo", upstream.URL))
	l, e := net.Listen("tcp", "127.0.0.1:0")
	check(e)
	port := l.Addr().(*net.TCPAddr).Port
	check(l.Close())
	check(d.Start(1, "", port))
	v, e := d.CodexPreview()
	check(e)
	check(d.SetCodexApp("hy4-flash", v.Revision))
	raw, e := os.ReadFile(v.Path)
	check(e)
	var cfg struct {
		Providers map[string]map[string]string `toml:"model_providers"`
	}
	check(toml.Unmarshal(raw, &cfg))
	p := cfg.Providers["seikogw"]
	send := func(status int) {
		req, e := http.NewRequest("POST", p["base_url"]+"/responses", strings.NewReader(`{"model":"gpt-6.3-astra","input":"hi"}`))
		check(e)
		req.Header.Set("Authorization", "Bearer "+p["experimental_bearer_token"])
		res, e := http.DefaultClient.Do(req)
		check(e)
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatal(res.StatusCode)
		}
	}
	send(200)
	v, e = d.CodexPreview()
	check(e)
	if v.Last == nil || v.Last.Provider != 1 || v.Last.Status != 200 || v.Last.Requested != "gpt-6.3-astra" || v.Last.Upstream != "hy4-flash" {
		t.Fatalf("unexpected result %+v", v.Last)
	}
	old := v.Revision
	if d.RebindCodex("hy4", old, 2, 0) == nil {
		t.Fatal("wrong provider accepted")
	}
	check(d.RebindCodex("hy4", old, 1, 0))
	if d.RebindCodex("hy4-flash", old, 1, 0) == nil {
		t.Fatal("stale switch accepted")
	}
	v, e = d.CodexPreview()
	check(e)
	if !v.Current || v.Model != "hy4" || v.Last != nil {
		t.Fatal("switch failed")
	}
	data, e := os.ReadFile(v.Path)
	check(e)
	if string(data) != string(raw) {
		t.Fatal("client config overwritten")
	}
	d.Stop()
	check(d.Start(1, "", port))
	send(401)
	check(d.RebindCodex(v.Model, v.Revision, 1, 0))
	send(200)
	v, e = d.CodexPreview()
	check(e)
	if v.Last == nil || v.Last.Upstream != "hy4" {
		t.Fatalf("resume failed %+v", v.Last)
	}
	check(d.SetCodexApp("", v.Revision))
	v, e = d.CodexPreview()
	check(e)
	if v.Last != nil {
		t.Fatal("stale session result")
	}
	send(401)
}
