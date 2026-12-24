package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
)

type loginTransport func(*http.Request) (*http.Response, error)

func (f loginTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCodexLoginRouting(t *testing.T) {
	const (
		extra   = "api/9/2/hy4"
		input   = `{"model":"gpt-demo","input":"private input","stream":true,"reasoning":{"effort":"high"},"tools":[{"type":"function","name":"abc"}]}`
		catalog = `{"extra":42,"models":[{"slug":"gpt-demo","context_window":272000,"new_flag":true},{"slug":"hidden","visibility":"hide"}]}`
		done    = "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"usage\":{\"input_tokens\":7,\"output_tokens\":3,\"total_tokens\":10}}}\n\n"
	)
	code, calls := 200, 0
	stream := done
	var path string
	peer := loginTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		path = r.URL.String()
		if r.Header.Get(CodexLoginHeader) != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("private headers")
		}
		result, ct := stream, "text/event-stream"
		if r.URL.Host == "chatgpt.com" {
			if r.URL.Scheme != "https" || r.Header.Get("Authorization") != "Bearer fake-login" || r.Header.Get("ChatGPT-Account-ID") != "test-account" {
				t.Fatal("missing official authentication")
			}
			switch r.URL.Path {
			case "/backend-api/codex/models":
				result, ct = catalog, "application/json"
			case "/backend-api/codex/responses":
				b, _ := io.ReadAll(r.Body)
				if string(b) != input {
					t.Fatal("modified official request")
				}
			case "/backend-api/codex/responses/compact":
				result, ct = `{"output":[]}`, "application/json"
			default:
				t.Fatal("wrong path")
			}
		} else {
			b, _ := io.ReadAll(r.Body)
			if r.URL.Host != "mock.invalid" || r.Header.Get("Authorization") != "Bearer demo-api" || r.Header.Get("ChatGPT-Account-ID") != "" || r.Header.Get("X-Codex-Turn-State") != "" || !strings.Contains(string(b), `"model":"hy4"`) {
				t.Fatal("wrong custom route or leaked credential")
			}
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {ct}, "Set-Cookie": {"secret"}, "Location": {"https://redirect.invalid"}, "X-Codex-Turn-State": {"turn"}}, Body: io.NopCloser(strings.NewReader(result))}, nil
	})
	key := config.KeyRef{ID: 2, Name: "up", Source: "local", Enabled: true}
	cfg, err := config.MappedRoutes([]config.SavedProvider{{ID: 9, Name: "custom", Enabled: true, URL: "https://mock.invalid", Keys: []config.KeyRef{key.WithLocalValue("demo-api", "https://mock.invalid")}}}, []config.Target{{ProviderID: 9, AccountID: 2, Model: extra, UpstreamModel: "hy4"}})
	if err != nil {
		t.Fatal(err)
	}
	cfg.GatewayKey = "admin"
	sink := new(capture)
	h, _, stats := newGateway(cfg, sink, "", peer)
	var b CodexBinding
	b.BindLogin("desktop", []string{extra}, []byte(`{"models":[{"slug":"api/9/2/hy4"}]}`))
	gw := b.Handler(h, "admin")
	call := func(key, url, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set(CodexLoginHeader, key)
		r.Header.Set("Authorization", "Bearer fake-login")
		r.Header.Set("Cookie", "private")
		r.Header.Set("ChatGPT-Account-ID", "test-account")
		r.Header.Set("X-Codex-Turn-State", "state")
		w := httptest.NewRecorder()
		gw.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Location") != "" || w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s: status %d, want %d", url, w.Code, want)
		}
		return w
	}
	const resp = CodexLoginPath + "/responses"
	call("wrong", resp, input, 404)
	call("desktop", responsesPath, input, 401)
	call("desktop", resp, `{"model":"api/9/2/other"}`, 403)
	if calls != 0 {
		t.Fatal("unexpected dispatch")
	}
	previous := b.Last()
	list := call("desktop", CodexLoginPath+"/models?client_version=1.2&unsafe=test", "", 200)
	if path != codexOfficial+"/models?client_version=1.2" || !strings.Contains(list.Body.String(), `"new_flag":true`) || !strings.Contains(list.Body.String(), extra) || !strings.Contains(list.Body.String(), "hidden") || b.Last() != previous {
		t.Fatal("catalog not merged")
	}
	w := call("desktop", resp, input, 200)
	e := sink.event
	if w.Body.String() != done || e.Provider != -2 || e.SourceKind != "subscription" || e.AccountRef != "" || e.StreamEnd != insight.Completed || e.Input != 7 || e.Output != 3 || e.Priced || !b.Last().Native || b.Last().Outcome != "success" || stats().Calls != 1 || e.Wire.Inbound != "high" || e.Wire.Attempts[0].Effort != "high" || w.Header().Get("X-Codex-Turn-State") != "turn" {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(e)
	for _, private := range []string{"fake-login", "private input", "test-account"} {
		if strings.Contains(string(raw), private) {
			t.Fatal("private event data")
		}
	}
	call("desktop", resp, strings.Replace(input, "gpt-demo", extra, 1), 200)
	if sink.event.Provider != 9 || b.Last().Native || b.Last().Upstream != "hy4" {
		t.Fatal("not custom")
	}
	call("desktop", resp+"/compact", `{"model":"gpt-demo","input":[]}`, 200)
	if path != codexOfficial+"/responses/compact" {
		t.Fatal("wrong compact URL")
	}
	stream = "data: {\"type\":\"response.output_text.delta\",\"delta\":\"ok\"}\n\n"
	call("desktop", resp, input, 200)
	if b.Last().Outcome != "unknown" || sink.event.StreamEnd != insight.MissingEnd {
		t.Fatal("truncated stream counted as success")
	}
	for _, status := range []int{401, 429, 405, 501, 302} {
		code = status
		before := calls
		expected := status
		if code == 302 {
			expected = 502
		}
		call("desktop", resp, input, expected)
		if calls != before+1 || sink.event.Attempts != 1 || sink.event.Status != expected {
			t.Fatal("unexpected retry or status", status)
		}
	}
	b.Bind("", "")
	call("desktop", resp, input, 404)
}

func TestCodexLoginCatalogDefault(t *testing.T) {
	extras := []byte(`{"models":[{"slug":"api/2/1/hy4","priority":1},{"slug":"group/dev","priority":2}]}`)
	for _, invalid := range []string{`{"models":[]}`, `{"models":[{"slug":"hidden","visibility":"hide"}]}`, `{"models":[{"slug":"api/2/1/hy4"}]}`} {
		if _, ok := mergeCodexModels([]byte(invalid), extras); ok {
			t.Fatal("unsafe catalog accepted")
		}
	}
	native := []byte(`{"models":[{"slug":"native","priority":42,"visibility":"list"}]}`)
	out, ok := mergeCodexModels(native, extras)
	var models []struct{ Priority int }
	if !ok || json.Unmarshal(out["models"], &models) != nil || len(models) != 3 || models[0].Priority != 42 || models[1].Priority <= 42 || models[2].Priority <= models[1].Priority {
		t.Fatal("custom models could preempt native default")
	}
}
