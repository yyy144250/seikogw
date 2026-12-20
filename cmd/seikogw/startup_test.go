package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
)

// 第一次启动创建目录和空库，写入配置后重新启动，验证模型请求能到达指定的服务商。
func TestStartupWithSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SeikoGW", "seikogw.db")
	t.Setenv("SEIKOGW_DB_PATH", path)
	t.Setenv("SEIKOGW_POLICY", "")
	t.Setenv("SEIKOGW_UPSTREAM_URL", "http://localhost:11434")
	t.Setenv("SEIKOGW_KEY", "client")
	cfg, err := loadConfig(t.Context())
	if err != nil || cfg.UpstreamURL != "http://localhost:11434" {
		t.Fatalf("旧版配置加载失败 %v", err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer demo-secret" || r.URL.Path != "/v1/chat/completions" {
			t.Error("上游凭证或路径错误")
		}
		fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer upstream.Close()
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, p := range []config.Provider{
		{Name: "personal", URL: upstream.URL, KeyEnv: "SEIKOGW_PROVIDER_DEMO"},
		{Name: "unused", URL: "https://example.org", KeyEnv: "SEIKOGW_PROVIDER_UNUSED"},
	} {
		if err := db.AddProvider(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	t.Log("已写入两个服务商，关闭临时数据库")
	t.Setenv("SEIKOGW_PROVIDER_UNUSED", "")
	t.Setenv("SEIKOGW_PROVIDER_DEMO", "")
	t.Setenv("SEIKOGW_POLICY", `{"Targets":[{"Provider":"personal","Model":"demo"}]}`)
	if _, err := loadConfig(t.Context()); err == nil {
		t.Fatal("使用中的服务商缺少密钥时应阻止启动")
	}
	t.Setenv("SEIKOGW_PROVIDER_DEMO", "demo-secret")
	cfg, err = loadConfig(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"demo","messages":[{"role":"user","content":"你好"}]}`))
	req.Header.Set("Authorization", "Bearer client")
	w := httptest.NewRecorder()
	server.New(cfg).ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("调用失败 %d %s", w.Code, w.Body.String())
	}
	t.Log("重新加载后，demo 请求通过 personal 到达模拟上游")
	t.Setenv("SEIKOGW_POLICY", `{"Providers":[{"Name":"personal","URL":"https://example.org"}],"Targets":[{"Provider":"personal"}]}`)
	if _, err := loadConfig(t.Context()); err == nil {
		t.Fatal("同名配置不能静默覆盖")
	}
}

// 如果数据库路径的父目录实际是普通文件，启动应失败，不应悄悄忽略用户配置。
func TestStartupBadDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(file, "seikogw.db"))
	if _, err := loadConfig(t.Context()); err == nil {
		t.Fatal("数据库目录不可用时应返回错误")
	}
}

// 第 14 课：两个凭证分别参与重试。手动停用最后一把 Key 时不能降级到匿名或旧上游。
func TestProviderSwitches(t *testing.T) {
	ctx := t.Context()
	sent := make(chan string, 10)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		sent <- auth
		if auth == "Bearer first" {
			w.WriteHeader(429)
			return
		}
		fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer upstream.Close()
	path := filepath.Join(t.TempDir(), "switch.db")
	t.Setenv("SEIKOGW_DB_PATH", path)
	t.Setenv("SEIKOGW_KEY", "client")
	t.Setenv("SEIKOGW_UPSTREAM_URL", upstream.URL)
	t.Setenv("SEIKOGW_PROVIDER_ONE", "first")
	t.Setenv("SEIKOGW_PROVIDER_TWO", "second")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.AddProvider(ctx, config.Provider{Name: "home", URL: upstream.URL, KeyEnv: "SEIKOGW_PROVIDER_ONE"}))
	rows, err := db.Catalog(ctx)
	must(err)
	id := rows[0].ID
	t.Setenv("SEIKOGW_POLICY", fmt.Sprintf(`{"Targets":[{"ProviderID":%d,"Model":"demo"}]}`, id))
	must(db.AddEnvKey(ctx, id, "backup", "SEIKOGW_PROVIDER_TWO"))
	must(db.RenameProvider(ctx, id, "renamed"))
	rows, err = db.Catalog(ctx)
	must(err)
	one, two := rows[0].Keys[0].ID, rows[0].Keys[1].ID
	check := func(status int, expected ...string) {
		t.Helper()
		cfg, err := loadConfig(ctx)
		must(err)
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"demo"}`))
		r.Header.Set("Authorization", "Bearer client")
		w := httptest.NewRecorder()
		server.New(cfg).ServeHTTP(w, r)
		if w.Code != status || len(sent) != len(expected) {
			t.Fatalf("状态 %d，上游尝试 %d 次", w.Code, len(sent))
		}
		for _, key := range expected {
			if <-sent != "Bearer "+key {
				t.Fatal("凭证选择错误")
			}
		}
	}
	check(200, "first", "second")
	must(db.SetKeyEnabled(ctx, id, one, false))
	t.Setenv("SEIKOGW_PROVIDER_ONE", "")
	check(200, "second")
	must(db.SetProviderEnabled(ctx, id, false))
	check(503)
	must(db.SetProviderEnabled(ctx, id, true))
	check(200, "second")
	must(db.SetKeyEnabled(ctx, id, two, false))
	check(503)
}
