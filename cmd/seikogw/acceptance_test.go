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
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/agent"
	"github.com/yyy144250/seikogw/internal/agent/workbuddy"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/plan"
	"github.com/yyy144250/seikogw/internal/server"
)

func TestDistributedGateway(t *testing.T) {
	var count atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			fmt.Fprint(w, `{"data":[{"id":"demo"},{"id":"other"}]}`)
			return
		}
		var b struct{ Model string }
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.Model != "demo" || r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("unexpected account or model")
			w.WriteHeader(400)
			return
		}
		count.Add(1)
		if r.URL.Path == "/v1/responses" {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: "+`{"type":"response.created","response":{"id":"resp_test","status":"in_progress","output":[]}}`+"\n\n"+
				"data: "+`{"type":"response.output_item.done","output_index":0,"item":{"type":"message","role":"assistant","id":"msg_test","status":"completed","content":[{"type":"output_text","text":"SEIKO_OK"}]}}`+"\n\n"+
				"data: "+`{"type":"response.completed","response":{"id":"resp_test","status":"completed","output":[],"usage":{"input_tokens":5,"output_tokens":2,"total_tokens":7}}}`+"\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok","role":"assistant"}}],"usage":{"prompt_tokens":4,"completion_tokens":1}}`)
	}))
	defer upstream.Close()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d, path, id := buddyFixture(t, upstream.URL)
	check(d.SyncSource(1, 1, ""))
	v, e := d.WorkBuddyState()
	check(e)
	check(d.SetWorkBuddy([]string{id}, freeCatalogPort(t), v.Revision))
	raw, e := os.ReadFile(path)
	check(e)
	var entries []struct{ ID, APIKey, URL string }
	check(json.Unmarshal(raw, &entries))
	if len(entries) != 1 || entries[0].ID != id || entries[0].APIKey == d.AccessKey() || entries[0].APIKey == "fake" {
		t.Fatal("invalid scoped key")
	}
	send := func(model string, status int) {
		r, e := http.NewRequest("POST", entries[0].URL, strings.NewReader(`{"model":"`+model+`","messages":[{"role":"user","content":"hello"}]}`))
		check(e)
		r.Header.Set("Authorization", "Bearer "+entries[0].APIKey)
		res, e := http.DefaultClient.Do(r)
		check(e)
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("got %d want %d", res.StatusCode, status)
		}
	}
	send(id, 200)
	send("api/1/1/other", 503)
	if e = d.SetVisible(id, false); e == nil {
		t.Fatal("hid a managed model")
	}
	d.Stop()
	next := new(Desktop)
	defer next.Stop()
	check(next.resumeService())
	send(id, 200)
	if count.Load() != 2 {
		t.Fatal("unexpected requests")
	}
	if os.Getenv("SEIKO_ACCEPT_CODEX") == "1" {
		_, e = next.Connect("codex", id)
		check(e)
		dir := t.TempDir()
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, next.launch["codex"].path, "exec", "--skip-git-repo-check", "--ephemeral", "--sandbox", "read-only", "Reply OK")
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "CODEX_HOME=" + dir, "NO_PROXY=127.0.0.1"}
		out, e := cmd.CombinedOutput()
		if e != nil || !strings.Contains(string(out), "SEIKO_OK") || count.Load() < 3 {
			t.Fatalf("CLI %v, requests %d: %.950s", e, count.Load(), out)
		}
	}
	v, e = next.WorkBuddyState()
	check(e)
	check(next.SetWorkBuddy(nil, v.Port, v.Revision))
	send(id, 401)
}

// Replace only the subscription transport, never read a real login during acceptance.
type loopbackPlan string

func (url loopbackPlan) Build(ctx context.Context, _ string, payload []byte, _ bool) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, "POST", string(url), bytes.NewReader(payload))
}

func TestMixedSources(t *testing.T) {
	endpoint := func(name string) string {
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var b struct{ Model string }
			if json.NewDecoder(r.Body).Decode(&b) != nil || b.Model != "demo" {
				t.Error("wrong upstream model")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: "+`{"type":"response.completed","response":{"id":"resp_%s","status":"completed","output":[]}}`+"\n\n", name)
		}))
		t.Cleanup(h.Close)
		return h.URL
	}
	d, _, api := buddyFixture(t, endpoint("api"))
	d.plans = &plan.Store{Path: filepath.Join(t.TempDir(), "plans.json")}
	if err := os.WriteFile(d.plans.Path, []byte(`{"Host":"test","Profiles":[{"ID":"sub"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	idx, path, err := readIndex()
	if err != nil {
		t.Fatal(err)
	}
	prefix := models.Source{Plan: "sub"}.Prefix()
	idx.Names[prefix] = []string{"demo"}
	if err = localfile.Write(path, idx); err != nil {
		t.Fatal(err)
	}
	cfg, err := d.unified()
	if err != nil {
		t.Fatal(err)
	}
	cfg.GatewayKey = "test"
	for n, target := range cfg.Policy.Targets {
		if driver, ok := target.Driver.(plan.Driver); ok {
			if driver.ID != "sub" || target.Model != prefix+"/demo" {
				t.Fatal("wrong subscription")
			}
			cfg.Policy.Targets[n].Driver = loopbackPlan(endpoint("subscription"))
		}
	}
	gw := server.New(cfg)
	for id, want := range map[string]string{api: "resp_api", prefix + "/demo": "resp_subscription"} {
		r := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"`+id+`","stream":true,"input":"hello"}`))
		r.Header.Set("Authorization", "Bearer test")
		w := httptest.NewRecorder()
		gw.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s: %d %s", id, w.Code, w.Body.String())
		}
	}
	t.Run("Codex mixed menu", func(t *testing.T) {
		t.Setenv("CODEX_HOME", t.TempDir())
		if err := d.StartUnified(freeCatalogPort(t)); err != nil {
			t.Fatal(err)
		}
		v, err := d.CodexPreview()
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{api, prefix + "/demo"}
		if err = d.SetCodexList(ids, v.Revision); err != nil {
			t.Fatal(err)
		}
		f, err := appLoad()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(f.menuPath())
		var menu struct {
			Models []struct {
				Slug string
				Name string `json:"display_name"`
			}
		}
		if err != nil || json.Unmarshal(raw, &menu) != nil || len(menu.Models) != 2 || menu.Models[0].Slug != api || menu.Models[1].Slug != ids[1] || menu.Models[0].Name == menu.Models[1].Name {
			t.Fatal("lost identity in Codex menu", err)
		}
		bound := d.codexBinding.Handler(gw, cfg.GatewayKey)
		for id, want := range map[string]string{api: "resp_api", ids[1]: "resp_subscription"} {
			req := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"`+id+`","stream":true,"input":"hello"}`))
			req.Header.Set("Authorization", "Bearer "+d.codexBinding.Token())
			w := httptest.NewRecorder()
			bound.ServeHTTP(w, req)
			if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
				t.Fatalf("wrong route for %s: %d", id, w.Code)
			}
		}
	})
}

func TestWorkBuddyLocalRoundTrip(t *testing.T) {
	if os.Getenv("SEIKO_ACCEPT_WORKBUDDY") != "1" {
		t.Skip("opt-in, read only")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(home, ".workbuddy", "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	a := workbuddy.Adapter{}
	b := agent.Binding{URL: "http://127.0.0.1:8080/v1/chat/completions", Token: "test", Models: models.Build(models.Source{Provider: 1, Key: 1}, []string{"demo", "other"})}
	added, err := a.Render(original, agent.Binding{}, b)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := a.Render(added, b, agent.Binding{})
	if err != nil {
		t.Fatal(err)
	}
	decode := func(raw []byte) any {
		var v any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if dec.Decode(&v) != nil {
			t.Fatal("invalid client file")
		}
		return v
	}
	if !reflect.DeepEqual(decode(original), decode(restored)) {
		t.Fatal("unrelated client data changed")
	}
}

func TestConcurrentBuddyClients(t *testing.T) {
	arrived := make(chan string, 2)
	release := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Model string }
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			w.WriteHeader(400)
			return
		}
		select {
		case arrived <- body.Model:
		case <-r.Context().Done():
			return
		}
		select {
		case <-release:
		case <-time.After(4 * time.Second):
			w.WriteHeader(504)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	}))
	defer up.Close()
	d, _, id := buddyFixture(t, up.URL)
	t.Setenv("CODEBUDDY_CONFIG_DIR", t.TempDir())
	port := freeCatalogPort(t)
	ids := map[string]string{buddyID: id, codeID: "api/1/1/other"}
	for name, model := range ids {
		v, e := d.BuddyStatus(name)
		if e != nil {
			t.Fatal(e)
		}
		if e = d.SetBuddy(name, []string{model}, port, v.Revision); e != nil {
			t.Fatal(e)
		}
	}
	p, _, e := loadService()
	if e != nil {
		t.Fatal(e)
	}
	send := func(name, model string) int {
		req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions", port), strings.NewReader(fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"demo"}]}`, model)))
		req.Header.Set("Authorization", "Bearer "+p.Clients[name].Token)
		r, e := http.DefaultClient.Do(req)
		if e != nil {
			return 0
		}
		defer r.Body.Close()
		return r.StatusCode
	}
	results := make(chan int, 2)
	for name, model := range ids {
		go func() { results <- send(name, model) }()
	}
	seen := map[string]bool{}
	for range 2 {
		select {
		case m := <-arrived:
			seen[m] = true
		case <-time.After(3 * time.Second):
			t.Fatal("requests not concurrent")
		}
	}
	close(release)
	if !seen["demo"] || !seen["other"] || <-results != 200 || <-results != 200 {
		t.Fatal(seen)
	}
	if send(codeID, id) != 503 || send(buddyID, ids[codeID]) != 503 {
		t.Fatal("cross-client model leak")
	}
}
