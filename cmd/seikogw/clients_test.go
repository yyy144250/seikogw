package main

import (
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLauncher(t *testing.T) {
	d := &Desktop{srv: &http.Server{}, active: 1, token: "never-echo", address: "127.0.0.1:8080"}
	defer d.clearClients()
	if _, e := d.Connect("codex", "a';echo bad"); e == nil {
		t.Fatal("model")
	}
	cmd, e := d.Connect("codex", "gpt-5")
	if e != nil || strings.Contains(cmd, d.token) {
		t.Fatal(e)
	}
	p := d.launch["codex"].path
	if e = d.Disconnect("codex"); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("still present")
	}
}
func TestClaudeProfile(t *testing.T) {
	b, e := launchBody("claude", "demo", "127.0.0.1:8080")
	if e != nil || !strings.Contains(b, "ANTHROPIC_AUTH_TOKEN") || !strings.Contains(b, "http://127.0.0.1:8080'") {
		t.Fatal(b, e)
	}
}

func TestBundledCodexLauncher(t *testing.T) {
	const bundled = "/Applications/ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex"
	if _, err := os.Stat(bundled); err != nil {
		t.Skip("未安装 ChatGPT 内置 Codex")
	}
	d := &Desktop{srv: &http.Server{}, active: 1, token: "test", address: "127.0.0.1:8080"}
	defer d.clearClients()
	if _, err := d.Connect("codex", "hy4-flash"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(d.launch["codex"].path, "--version")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "codex-cli") {
		t.Fatal(err, string(out))
	}
}

func TestProfileLifecycle(t *testing.T) {
	d := &Desktop{srv: &http.Server{}, active: 1, token: "test", address: "127.0.0.1:8080"}
	defer d.clearClients()
	if _, err := d.ConnectProfile("hy4-flash", 0); err == nil {
		t.Fatal("invalid context")
	}
	if _, err := d.ConnectProfile("hy4-flash", 1024000); err != nil {
		t.Fatal(err)
	}
	l := d.launch["codex"]
	if !strings.Contains(string(l.content), "model_catalog_json") {
		t.Fatal("missing override")
	}
	if info, err := os.Stat(l.catalog); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("catalog permissions")
	}
	if err := d.Disconnect("codex"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.catalog); !os.IsNotExist(err) {
		t.Fatal("catalog left behind")
	}
}
