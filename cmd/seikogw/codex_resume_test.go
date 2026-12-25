package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/localfile"
	"github.com/yyy144250/seikogw/internal/server"
)

// Probe only the local authentication boundary, never forward a request.
func checkNativeRoute(t *testing.T, address, id string, want int) {
	t.Helper()
	c := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second}
	res, err := c.Post("http://"+address+server.CodexBuiltinPath+id+"/responses", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != want {
		t.Fatalf("native POST status %d, want %d", res.StatusCode, want)
	}
}

func TestCodexLoginResume(t *testing.T) {
	for _, mode := range []string{"gateway", "desktop", "mixed", "no-extras"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("CODEX_HOME", t.TempDir())
			d, _, extra := buddyFixture(t, "http://127.0.0.1:12345")
			port := freeCatalogPort(t)
			ids := []string{extra}
			if mode == "no-extras" {
				ids = nil
				tempDB(t)
			}
			if err := d.StartCodexGateway(port); err != nil {
				t.Fatal(err)
			}
			v, err := d.CodexPreview()
			if err != nil {
				t.Fatal(err)
			}
			if err = d.SetCodexLogin(ids, v.Revision, true); err != nil {
				t.Fatal(err)
			}
			f, err := appLoad()
			if err != nil {
				t.Fatal(err)
			}
			addr, id := f.saved.Address, f.saved.BuiltinID
			checkNativeRoute(t, addr, id, 401)
			if mode == "mixed" {
				wb, e := d.WorkBuddyState()
				if e != nil {
					t.Fatal(e)
				}
				if e = d.SetWorkBuddy(ids, port, wb.Revision); e != nil {
					t.Fatal(e)
				}
			}
			d.Stop()
			next := new(Desktop)
			defer next.Stop()
			if mode == "gateway" {
				err = next.StartUnified(port)
			} else {
				err = next.resumeService()
			}
			if err != nil {
				t.Fatal(err)
			}
			if next.srv == nil {
				t.Fatal("gateway was not resumed")
			}
			checkNativeRoute(t, addr, id, 401)
			checkNativeRoute(t, addr, "00000000-0000-4000-8000-000000000001", 404)
			if v, err = next.CodexPreview(); err != nil || !v.Current || !v.Builtin || v.Last != nil {
				t.Fatal("invalid restored status", err)
			}
			now, err := os.ReadFile(f.path)
			if err != nil || !bytes.Equal(now, f.data) {
				t.Fatal("config was rewritten", err)
			}
			if err = next.SetCodexApp("", v.Revision); err != nil {
				t.Fatal(err)
			}
			checkNativeRoute(t, addr, id, 404)
			next.Stop()
			if err = next.resumeService(); err != nil {
				t.Fatal(err)
			}
			if next.codexBinding.UsesLogin() {
				t.Fatal("restored a disconnected client")
			}
		})
	}
}

func TestCodexLoginRejectsChangedBinding(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	d, _, _ := buddyFixture(t, "http://127.0.0.1:12345")
	port := freeCatalogPort(t)
	if err := d.StartCodexGateway(port); err != nil {
		t.Fatal(err)
	}
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	if err = d.SetCodexLogin(nil, v.Revision, true); err != nil {
		t.Fatal(err)
	}
	f, err := appLoad()
	if err != nil {
		t.Fatal(err)
	}
	d.Stop()
	other := freeCatalogPort(t)
	for other == port {
		other = freeCatalogPort(t)
	}
	if err = d.StartUnified(other); err != nil {
		t.Fatal(err)
	}
	checkNativeRoute(t, fmt.Sprintf("127.0.0.1:%d", other), f.saved.BuiltinID, 404)
	d.Stop()
	if err = os.WriteFile(f.path, bytes.Replace(f.data, []byte(server.CodexBuiltinPath), []byte("/changed/"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if err = d.StartUnified(port); err != nil {
		t.Fatal(err)
	}
	checkNativeRoute(t, f.saved.Address, f.saved.BuiltinID, 404)
	if d.codexBinding.UsesLogin() {
		t.Fatal("restored an edited binding")
	}
}

func TestCodexResumeMissingExtra(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	d, _, extra := buddyFixture(t, "http://127.0.0.1:12345")
	port := freeCatalogPort(t)
	if err := d.StartCodexGateway(port); err != nil {
		t.Fatal(err)
	}
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	if err = d.SetCodexLogin([]string{extra}, v.Revision, true); err != nil {
		t.Fatal(err)
	}
	f, err := appLoad()
	if err != nil {
		t.Fatal(err)
	}
	d.Stop()
	idx, path, err := readIndex()
	if err != nil {
		t.Fatal(err)
	}
	idx.Hidden[extra] = true
	if err = localfile.Write(path, idx); err != nil {
		t.Fatal(err)
	}
	if err = d.resumeService(); err != nil {
		t.Fatal(err)
	}
	v, err = d.CodexPreview()
	if err != nil || !v.Current || !v.ExtrasUnavailable {
		t.Fatal("missing degraded state", err)
	}
	token := d.codexBinding.Token()
	calls := 0
	peer := fakeCodexOfficial(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "chatgpt.com" || r.Header.Get("Authorization") != "Bearer simulated" {
			return nil, fmt.Errorf("wrong destination or authorization")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader("data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_test\",\"status\":\"completed\"}}\n\n"))}, nil
	})
	handler := d.codexBinding.Handler(server.NewIsolated(peer), "gateway")
	send := func(path, model string, want int) {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(fmt.Sprintf(`{"model":%q,"stream":true,"input":"local"}`, model)))
		req.Header.Set("Authorization", "Bearer simulated")
		if strings.HasPrefix(path, server.CodexLoginPath) {
			req.Header.Set(server.CodexLoginHeader, token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("status %d, want %d", w.Code, want)
		}
	}
	send(server.CodexBuiltinPath+f.saved.BuiltinID+"/responses", "gpt-demo", 200)
	send(server.CodexLoginPath+"/responses", extra, 403)
	if calls != 1 {
		t.Fatalf("got %d upstream calls", calls)
	}
	delete(idx.Hidden, extra)
	if err = localfile.Write(path, idx); err != nil {
		t.Fatal(err)
	}
	if err = d.RebindCodex("", v.Revision, unifiedRoute, 0); err != nil {
		t.Fatal(err)
	}
	v, err = d.CodexPreview()
	if err != nil || !v.Current || v.ExtrasUnavailable {
		t.Fatal("failed to recover extras", err)
	}
}
