package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/server"
)

func setupCodexProvider(t *testing.T, upstream, original string) (*Desktop, string, AppPreview) {
	t.Helper()
	t.Setenv("CODEX_HOME", t.TempDir())
	d, _, id := buddyFixture(t, upstream)
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(v.Path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	v, err = d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	if err = d.SetCodexProvider([]string{id}, v.Revision); err != nil {
		t.Fatal(err)
	}
	v, err = d.CodexPreview()
	if err != nil || !v.Current || !v.Separate || v.InUse {
		t.Fatal("provider registration", err)
	}
	return d, id, v
}

func TestCodexProvider(t *testing.T) {
	const orig = "model='native' # keep\nmodel_provider='openai'\n[projects.demo]\ntrust_level='trusted'\n"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Model string }
		if r.URL.Path != "/v1/responses" || json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != "demo" {
			t.Error("unexpected upstream")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"resp_local","output":[],"status":"completed"}`)
	}))
	defer up.Close()
	d, id, v := setupCodexProvider(t, up.URL, orig)
	f, err := appLoad()
	if err != nil || !bytes.HasPrefix(f.data, []byte(orig)) || bytes.Contains(f.data, []byte("model_catalog_json")) || !bytes.Contains(f.data, []byte(server.CodexCatalogPath)) {
		t.Fatal("changed global config", err)
	}
	if _, err = os.Stat(f.menuPath()); !os.IsNotExist(err) {
		t.Fatal("unexpected global catalog")
	}
	token := d.codexBinding.Token()
	check := func(model, key string, status int) {
		t.Helper()
		url := "http://" + v.Address
		method := "GET"
		path := server.CodexCatalogPath + "?client_version=0.180.0"
		if model != "" {
			method, path = "POST", "/v1/responses"
		}
		req, err := http.NewRequest(method, url+path, strings.NewReader(fmt.Sprintf(`{"model":%q,"input":"test"}`, model)))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("%s %s: %d want %d", method, model, res.StatusCode, status)
		}
		if model == "" && status == 200 {
			var b struct{ Models []struct{ Slug string } }
			if json.NewDecoder(res.Body).Decode(&b) != nil || len(b.Models) != 1 || b.Models[0].Slug != id || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("wrong catalog")
			}
		}
	}
	check("", d.token, 401)
	check("", token, 200)
	check("native", token, 403)
	check("api/1/1/other", token, 403)
	check(id, token, 200)
	if d.codexBinding.Last().Upstream != "demo" {
		t.Fatal("no upstream")
	}
	d.codexBinding.Bind("", "")
	check("", token, 404)
	if err = d.RebindCodex(v.Model, v.Revision, unifiedRoute, 0); err != nil {
		t.Fatal(err)
	}
	check("", token, 200)
	write := func(text string) AppPreview {
		if err := os.WriteFile(v.Path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := d.CodexPreview()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	bad := write(strings.Replace(string(f.data), "model_catalog_url", "custom_url", 1))
	if !bad.Conflict || d.SetCodexApp("", bad.Revision) == nil {
		t.Fatal("ignored provider changes")
	}
	active := write(strings.Replace(string(f.data), "'openai'", "'seikogw'", 1))
	if !active.InUse || !active.Current || d.SetCodexApp("", active.Revision) == nil {
		t.Fatal("removed active provider")
	}
	next := write(strings.Replace(string(f.data), "'native'", "'native-new'", 1) + "\n[projects.second]\ntrust_level='trusted'\n")
	if err = d.SetCodexApp("", next.Revision); err != nil {
		t.Fatal(err)
	}
	check("", token, 404)
	restored, err := os.ReadFile(v.Path)
	if err != nil || bytes.Contains(restored, []byte("seikogw")) || !bytes.Contains(restored, []byte("model='native-new' # keep")) || !bytes.Contains(restored, []byte("projects.second")) {
		t.Fatal("bad merge", err)
	}
}

// 验证实际 Codex app-server 的两份独立菜单。无登录、无外部上游、无模型生成。
func TestCodexProviderCLI(t *testing.T) {
	if os.Getenv("SEIKOGW_TEST_CODEX") != "1" {
		t.Skip("requires local Codex CLI")
	}
	mock := httptest.NewServer(http.NotFoundHandler())
	defer mock.Close()
	d, id, view := setupCodexProvider(t, mock.URL, "sandbox_mode='read-only'\ncheck_for_update_on_startup=false\n[analytics]\nenabled=false\n")
	providers, custom, native := readCodexMenus(t, mock.URL)
	t.Logf("providers %v, custom %v, default count %d", providers, custom, len(native))
	if !slices.Contains(providers, "openai") || !slices.Contains(providers, "seikogw") || !slices.Equal(custom, []string{id}) || len(native) == 0 || slices.Contains(native, id) {
		t.Fatal("provider catalogs not independent")
	}

	// 切到旧的全局菜单模式，验证同一版本可以重新读取两项，且不会混入原生目录。
	if err := d.SetCodexApp("", view.Revision); err != nil {
		t.Fatal(err)
	}
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{id, "api/1/1/other"}
	if err := d.SetCodexList(ids, v.Revision); err != nil {
		t.Fatal(err)
	}
	_, _, combined := readCodexMenus(t, mock.URL)
	if !slices.Equal(combined, ids) {
		t.Fatalf("unexpected combined menu: %v", combined)
	}
	t.Logf("combined menu %v", combined)
}

func readCodexMenus(t *testing.T, baseURL string) ([]string, []string, []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server")
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + cmd.Dir, "CODEX_HOME=" + os.Getenv("CODEX_HOME"), "OPENAI_BASE_URL=" + baseURL + "/default", "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=127.0.0.1,localhost"}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { in.Close(); cancel(); cmd.Wait() }()
	enc, dec := json.NewEncoder(in), json.NewDecoder(out)
	n := 0
	call := func(method string, params any) []string {
		t.Helper()
		n++
		if err := enc.Encode(map[string]any{"id": n, "method": method, "params": params}); err != nil {
			t.Fatal(err)
		}
		for {
			var reply struct {
				ID     int
				Error  json.RawMessage
				Result struct{ Data []struct{ ID string } }
			}
			if err := dec.Decode(&reply); err != nil {
				t.Fatal(err)
			}
			if reply.ID != n {
				continue
			}
			if reply.Error != nil {
				t.Fatalf("RPC %s failed", method)
			}
			var ids []string
			for _, m := range reply.Result.Data {
				ids = append(ids, m.ID)
			}
			return ids
		}
	}
	call("initialize", map[string]any{"clientInfo": map[string]string{"name": "seikoqa", "version": "0.1.0"}, "capabilities": map[string]bool{"experimentalApi": true}})
	return call("modelProvider/list", map[string]string{}), call("model/list", map[string]string{"modelProvider": "seikogw"}), call("model/list", map[string]string{})
}

func TestCodexMenuSwitchAndRestore(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	d, _, id := buddyFixture(t, "http://127.0.0.1:12345")
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	const other = "api/1/1/other"
	if err = d.SetCodexList([]string{id, other}, v.Revision); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(v.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"not-selected", other} {
		switched := bytes.Replace(data, []byte(id), []byte(target), 1)
		if err = os.WriteFile(v.Path, switched, 0600); err != nil {
			t.Fatal(err)
		}
		v, err = d.CodexPreview()
		if err != nil || v.Conflict != (target != other) {
			t.Fatal("unexpected menu conflict", target, v.Conflict, err)
		}
	}
	if err = d.SetCodexApp("", v.Revision); err != nil {
		t.Fatal(err)
	}
	v, err = d.CodexPreview()
	if err != nil || v.Connected || v.OriginalModel != "" || v.OriginalProvider != "" {
		t.Fatal("failed to restore defaults")
	}
}
