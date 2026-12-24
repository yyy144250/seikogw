package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestCodexLoginLifecycle(t *testing.T) {
	for _, empty := range []bool{true, false} {
		t.Run(fmt.Sprint("empty-", empty), func(t *testing.T) {
			t.Setenv("CODEX_HOME", t.TempDir())
			var d *Desktop
			var ids []string
			if empty {
				tempDB(t)
				d = &Desktop{}
				t.Cleanup(d.Stop)
			} else {
				var id string
				d, _, id = buddyFixture(t, "http://127.0.0.1:12345")
				ids = []string{id}
			}
			port := freeCatalogPort(t)
			if err := d.StartCodexGateway(port); err != nil {
				t.Fatal(err)
			}
			v, err := d.CodexPreview()
			if err != nil {
				t.Fatal(err)
			}
			const src = "model='gpt-demo'\nmodel_provider='openai' # default\n[projects.demo]\ntrust_level='trusted'\n"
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
			v = write(src)
			if err = d.SetCodexLogin(ids, v.Revision, !empty); err != nil {
				t.Fatal(err)
			}
			v, err = d.CodexPreview()
			if err != nil || !v.Current || !v.Login || !d.codexBinding.UsesLogin() {
				t.Fatal("login not active", err)
			}
			f, err := appLoad()
			if err != nil || !bytes.Contains(f.data, []byte("model='gpt-demo'")) || bytes.Contains(f.data, []byte("experimental_bearer_token")) || !bytes.Contains(f.data, []byte("requires_openai_auth = true")) {
				t.Fatal("bad preview", err)
			}
			bad := write(strings.Replace(string(f.data), "requires_openai_auth = true", "requires_openai_auth = false", 1))
			if !bad.Conflict || d.SetCodexApp("", bad.Revision) == nil {
				t.Fatal("overwrote provider")
			}
			if v.Builtin == empty || bytes.Contains(f.data, []byte("openai_base_url")) == empty {
				t.Fatal("wrong built-in opt-in state")
			}
			if !empty {
				edited := write(strings.Replace(string(f.data), server.CodexBuiltinPath, "/other/", 1))
				if !edited.Conflict || d.SetCodexApp("", edited.Revision) == nil {
					t.Fatal("overwrote edited openai_base_url")
				}
			}
			selected := "gpt-new"
			if !empty {
				selected = ids[0]
			}
			v = write(strings.Replace(string(f.data), "gpt-demo", selected, 1) + "\n[projects.more]\ntrust_level='trusted'\n")
			if v.Conflict || !v.Current {
				t.Fatal("model changes should be allowed")
			}
			d.Stop()
			if err = d.StartCodexGateway(port); err != nil {
				t.Fatal(err)
			}
			if err = d.RebindCodex("", v.Revision, unifiedRoute, 0); err != nil || !d.codexBinding.UsesLogin() {
				t.Fatal("failed to restore binding", err)
			}
			if err = d.SetCodexApp("", v.Revision); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(v.Path)
			if !empty {
				selected = "gpt-demo"
			}
			if err != nil || bytes.Contains(data, []byte("openai_base_url")) || bytes.Contains(data, []byte("seikogw")) || bytes.Contains(data, []byte(server.CodexLoginHeader)) || !bytes.Contains(data, []byte(selected)) || !bytes.Contains(data, []byte("[projects.more]")) || !bytes.Contains(data, []byte("# default")) {
				t.Fatal("bad merge", err)
			}
		})
	}
}

type fakeCodexOfficial func(*http.Request) (*http.Response, error)

func (f fakeCodexOfficial) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// No external transport. Codex uses a synthetic login in an isolated file store.
func TestCodexLoginCLI(t *testing.T) {
	if os.Getenv("SEIKOGW_TEST_CODEX") != "1" {
		t.Skip("requires local Codex")
	}
	home := t.TempDir()
	dir := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	const native = "gpt-demo"
	const extra = "api/1/2/hy4-flash"
	entry := func(slug string) []byte {
		raw, err := json.Marshal(map[string]any{"models": []any{catalogEntry(slug, 32000)}})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	peer := fakeCodexOfficial(func(req *http.Request) (*http.Response, error) {
		nativeRoute := req.URL.Host == "chatgpt.com" && req.Header.Get("Authorization") == "Bearer simulated"
		customRoute := req.URL.Host == "diagnostic.invalid" && req.Header.Get("Authorization") == "" && req.Header.Get("ChatGPT-Account-ID") == ""
		if (!nativeRoute && !customRoute) || req.Header.Get(server.CodexLoginHeader) != "" {
			t.Error("unexpected request destination or auth")
			return nil, fmt.Errorf("unexpected route")
		}
		content := "application/json"
		body := string(entry(native))
		switch req.URL.Path {
		case "/backend-api/codex/models":
		case "/backend-api/codex/responses", "/v1/responses":
			var input struct{ Model string }
			if json.NewDecoder(req.Body).Decode(&input) != nil || nativeRoute && input.Model != native || customRoute && input.Model != extra {
				t.Error("wrong model destination")
				return nil, fmt.Errorf("unexpected model")
			}
			content = "text/event-stream"
			if nativeRoute {
				content = "application/json"
			} // mislabeled SSE from a proxy
			body = `data: {"type":"response.created","response":{"id":"resp_test","status":"in_progress","output":[]}}

data: {"type":"response.output_item.added","output_index":0,"item":{"type":"message","id":"msg_test","role":"assistant","content":[]}}

data: {"type":"response.output_text.delta","output_index":0,"content_index":0,"item_id":"msg_test","delta":"SEIKO_OK"}

data: {"type":"response.output_item.done","output_index":0,"item":{"type":"message","id":"msg_test","role":"assistant","content":[{"type":"output_text","text":"SEIKO_OK"}]}}

data: {"type":"response.completed","response":{"id":"resp_test","status":"completed","usage":{"input_tokens":7,"output_tokens":3,"total_tokens":10}}}

`
		default:
			t.Error("unexpected path")
			return nil, fmt.Errorf("unexpected path")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {content}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	var b server.CodexBinding
	b.BindLogin("local", "demo", []string{extra}, entry(extra))
	dbPath := filepath.Join(t.TempDir(), "activity.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	journal := db.Journal()
	defer journal.Close()
	handler := b.Handler(server.NewObserved(peer, journal), "gateway")
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, server.CodexBuiltinPath) {
			t.Log("builtin", r.Method, r.Header.Get("Upgrade"), r.Header.Get("Content-Encoding"))
		}
		if strings.HasPrefix(r.URL.Path, "/default/") {
			t.Error("unexpected default provider path")
		}
		handler.ServeHTTP(w, r)
	}))
	defer gw.Close()
	a := appBackup{BuiltinID: "demo", Login: true, Address: strings.TrimPrefix(gw.URL, "http://"), Original: []byte("cli_auth_credentials_store='file'\nsandbox_mode='read-only'\ncheck_for_update_on_startup=false\n[analytics]\nenabled=false\n")}
	data, err := a.render("local")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(home, "config.toml"), data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	run := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, "codex", args...)
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "CODEX_HOME=" + home, "PATH=/usr/bin:/bin", "OPENAI_BASE_URL=" + gw.URL + "/default", "HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=127.0.0.1,localhost"}
		return cmd
	}
	save := run("login", "--with-api-key")
	save.Stdin = strings.NewReader("simulated")
	if err = save.Run(); err != nil {
		t.Fatal(err)
	}
	_, _, menu := readCodexMenus(t, gw.URL)
	t.Log("merged", menu)
	if len(menu) < 2 || menu[0] != native || !slices.Contains(menu, extra) {
		t.Fatal("incomplete merged menu")
	}
	const prompt = "Reply with SEIKO_OK only. Do not use tools."
	var oldID string
	for i, model := range []string{native, extra, native, native} {
		file := filepath.Join(dir, fmt.Sprintf("reply-%d.txt", i))
		cmd := run("exec", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "-m", model, "-o", file, prompt)
		if i >= 2 {
			// Create one persistent built-in thread, then resume its exact ID
			// after restoring the SeikoGW default. HOME is still temporary.
			if i == 2 {
				cmd = run("-c", `model_provider="openai"`, "exec", "--json", "--skip-git-repo-check", "--sandbox", "read-only", "-m", model, "-o", file, prompt)
			} else {
				cmd = run("exec", "--skip-git-repo-check", "--sandbox", "read-only", "resume", "-o", file, oldID, prompt)
			}
			cmd.Env = slices.DeleteFunc(cmd.Env, func(s string) bool { return strings.HasPrefix(s, "OPENAI_BASE_URL=") })
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatal("Codex exec", i, err, b.Last())
		}
		if i == 2 {
			var event struct {
				ID string `json:"thread_id"`
			}
			if err := json.NewDecoder(bytes.NewReader(out)).Decode(&event); err != nil || event.ID == "" {
				t.Fatal("missing temporary thread id", err)
			}
			oldID = event.ID
		}
		raw, err := os.ReadFile(file)
		last := b.Last()
		if err != nil || strings.TrimSpace(string(raw)) != "SEIKO_OK" || last == nil || last.Builtin != (i >= 2) || last.Native != (model == native) || last.Status != 200 {
			t.Fatal("missing response", i, model, err, last)
		}
	}
	gw.Close()
	journal.Close()
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	page, err := reopened.Activity(store.ActivityQuery{Client: "codex-login", Limit: 8})
	if err != nil || page.Count != 3 || page.Successful != 3 || len(page.Rows) != 3 || page.Rows[0].Input != 7 || page.Rows[0].Output != 3 || page.Rows[0].Priced {
		t.Fatal("missing persisted usage", err, page.Count, page.Successful)
	}
	if !page.Rows[0].CodexBuiltin || !page.Rows[1].CodexBuiltin || page.Rows[2].CodexBuiltin || page.Rows[0].Session == "" || page.Rows[0].Session != page.Rows[1].Session {
		t.Fatal("missing resumed session evidence")
	}
	t.Log("Codex CLI → mock official → SQLite", page.Rows[0].Model, page.Rows[0].StreamEnd, page.Rows[0].Input, page.Rows[0].Output)
	custom, err := reopened.Activity(store.ActivityQuery{Client: "codex-app", Limit: 8})
	if err != nil || custom.Count != 1 || custom.Successful != 1 || len(custom.Rows) != 1 || custom.Rows[0].Model != extra {
		t.Fatal("missing custom entry", err)
	}
	t.Log("Codex CLI → mock custom → SQLite", custom.Rows[0].Model, custom.Rows[0].StreamEnd)
}
