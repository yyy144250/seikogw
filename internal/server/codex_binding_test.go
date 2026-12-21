package server

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCodexBinding(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Model, Input string }
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Input != "hi" {
			t.Error("body")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"model": body.Model})
	}))
	defer up.Close()
	var b CodexBinding
	h := b.Handler(New(config.Config{GatewayKey: "normal", UpstreamURL: up.URL}), "normal")
	call := func(token, model string, status int) {
		r := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"gpt-6.3-astra","input":"hi"}`))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || !strings.Contains(w.Body.String(), model) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	b.Bind("desktop", "hy4-flash")
	call("desktop", "hy4-flash", 200)
	call("normal", "gpt-6.3-astra", 200)
	b.Bind("", "")
	call("desktop", "", 401)
}
