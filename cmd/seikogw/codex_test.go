package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/server"
)

// 真实 CLI + 临时 SQLite + 两个回环 HTTP 服务。普通单元测试不依赖 Codex 安装。
func TestCodexCLI(t *testing.T) {
	if os.Getenv("SEIKOGW_TEST_CODEX") != "1" {
		t.Skip("设置 SEIKOGW_TEST_CODEX=1 启用本地 Codex 实测")
	}
	tempDB(t)
	model := "gpt-5"
	profile := os.Getenv("SEIKO_PROFILE_TEST") == "1"
	if profile {
		model = "hy4-flash"
	}
	bridge := os.Getenv("SEIKO_CHAT_TEST") == "1"
	var seen atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bridge && r.URL.Path == "/v1/responses" {
			w.WriteHeader(405)
			return
		}
		var body struct {
			Model  string
			Stream bool
		}
		if r.Method != "POST" || (!bridge && r.URL.Path != "/v1/responses" || bridge && r.URL.Path != "/v1/chat/completions") || r.Header.Get("Authorization") != "Bearer mock-upstream" || json.NewDecoder(r.Body).Decode(&body) != nil || !body.Stream || body.Model != model {
			t.Error("请求路径、模型、流式标记或上游凭证不匹配")
			w.WriteHeader(400)
			return
		}
		seen.Store(true)
		w.Header().Set("Content-Type", "text/event-stream")
		if bridge {
			fmt.Fprint(w, "data: "+`{"choices":[{"delta":{"content":"SEIKO_OK"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
			return
		}
		// 增量用于显示，完整消息用于客户端保存最终答案。
		for _, event := range []string{
			`{"type":"response.created","response":{"id":"resp_demo","status":"in_progress","output":[]}}`,
			`{"type":"response.output_item.added","output_index":0,"item":{"type":"message","id":"msg_demo","role":"assistant","content":[]}}`,
			`{"type":"response.output_text.delta","output_index":0,"content_index":0,"item_id":"msg_demo","delta":"SEIKO_OK"}`,
			`{"type":"response.output_item.done","output_index":0,"item":{"type":"message","id":"msg_demo","role":"assistant","content":[{"type":"output_text","text":"SEIKO_OK"}]}}`,
			`{"type":"response.completed","response":{"id":"resp_demo","status":"completed","usage":{"input_tokens":7,"output_tokens":3,"total_tokens":10}}}`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", event)
			w.(http.Flusher).Flush()
		}
	}))
	defer upstream.Close()
	cli(t, "", false, "provider", "add", "mock", upstream.URL, "SEIKOGW_PROVIDER_MOCK")
	t.Setenv("SEIKOGW_PROVIDER_MOCK", "mock-upstream")
	t.Setenv("SEIKOGW_KEY", "mock-client")
	t.Setenv("SEIKOGW_POLICY", fmt.Sprintf(`{"Targets":[{"ProviderID":1,"Model":"%s"}]}`, model))
	cfg, err := loadConfig(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewServer(server.New(cfg))
	defer gateway.Close()

	// 子进程只接收练习配置，不继承用户的 API Key、个人配置目录或项目文件。
	dir := t.TempDir()
	home := filepath.Join(dir, "codex")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	settings := fmt.Sprintf(`model_provider = "seiko"
model = "gpt-5"
[model_providers.seiko]
name = "SeikoGW"
base_url = "%s/v1"
env_key = "SEIKO_CLIENT_KEY"
wire_api = "responses"
request_max_retries = 0
stream_max_retries = 0
[analytics]
enabled = false
`, gateway.URL)
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	output := filepath.Join(dir, "answer.txt")
	cmd := exec.CommandContext(ctx, "codex", "exec", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "-o", output, "Reply with SEIKO_OK only. Do not use tools.")
	if profile || os.Getenv("SEIKO_LAUNCH_TEST") == "1" {
		d := &Desktop{srv: &http.Server{}, active: 1, token: "mock-client", address: strings.TrimPrefix(gateway.URL, "http://")}
		defer d.clearClients()
		var e error
		if profile {
			_, e = d.ConnectProfile(model, 1024000)
		} else {
			_, e = d.Connect("codex", model)
		}
		if e != nil {
			t.Fatal(e)
		}
		cmd.Path = d.launch["codex"].path
		os.Remove(filepath.Join(home, "config.toml"))
	}
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "CODEX_HOME=" + home, "PATH=" + os.Getenv("PATH"), "SEIKO_CLIENT_KEY=mock-client"}
	if profile {
		probe := exec.CommandContext(ctx, cmd.Path, "debug", "models")
		probe.Dir = dir
		probe.Env = cmd.Env
		b, e := probe.Output()
		var catalog struct {
			Models []struct {
				Slug   string
				Window int `json:"context_window"`
			}
		}
		if e != nil || json.Unmarshal(b, &catalog) != nil || len(catalog.Models) != 1 || catalog.Models[0].Slug != model || catalog.Models[0].Window != 1024000 {
			t.Fatal("CLI 没有加载预期的模型和窗口", e)
		}
	}
	log, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("codex exec: %v %.1000s", err, log)
	}
	if profile && strings.Contains(string(log), "fallback metadata") {
		t.Fatal("未加载模型目录")
	}
	answer, err := os.ReadFile(output)
	if err != nil || !seen.Load() || strings.TrimSpace(string(answer)) != "SEIKO_OK" {
		t.Fatal("未验证最终消息", err)
	}
	t.Log("Codex → SeikoGW → 模拟 Responses 上游 → Codex 收到 SEIKO_OK")
}
