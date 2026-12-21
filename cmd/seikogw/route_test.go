package main

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/server"
	"github.com/yyy144250/seikogw/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAliasFallback(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	for i, model := range []string{"first", "second"} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var m struct{ Model string }
			json.NewDecoder(r.Body).Decode(&m)
			if m.Model != model {
				t.Error(m.Model)
			}
			if i == 0 {
				w.WriteHeader(429)
			} else {
				w.Write([]byte("{}"))
			}
		}))
		defer up.Close()
		if e := d.Add(model, up.URL); e != nil {
			t.Fatal(e)
		}
		if e := d.SaveRoute(store.Route{Alias: "code", Provider: int64(i + 1), Model: model, Weight: 1, Priority: i}); e != nil {
			t.Fatal(e)
		}
	}
	cfg, e := routeConfig(-1, "")
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	server.New(cfg).ServeHTTP(w, httptest.NewRequest("POST", "/v1/responses", strings.NewReader(`{"model":"code"}`)))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
