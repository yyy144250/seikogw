package peer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestPairing(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	h, e := Listen("127.0.0.1:0", func(g Grant, w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("peer authorization escaped")
		}
		w.WriteHeader(204)
	})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	if _, e := Listen("0.0.0.0:0", nil); e == nil {
		t.Fatal("wildcard")
	}
	if _, e := h.Invite(Scope{}); e == nil {
		t.Fatal("no scope")
	}
	old, _ := h.Invite(Scope{Usage: true})
	code, _ := h.Invite(Scope{Usage: true})
	if _, e := Pair(ctx, old); e == nil {
		t.Fatal("old code")
	}
	l, e := Pair(ctx, code)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if _, e := Pair(ctx, code); e == nil {
		t.Fatal("reused")
	}
	check := func(l *Link, method, url string, status int) {
		t.Helper()
		res, e := l.Do(ctx, method, url, nil)
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != status {
			t.Fatal(url, res.StatusCode)
		}
	}
	check(l, "GET", "/usage", 204)
	check(l, "GET", "/dashboard", 403)
	check(l, "POST", "/v1/responses", 403)
	code, _ = h.Invite(Scope{Models: []string{"demo"}})
	model, e := Pair(ctx, code)
	if e != nil {
		t.Fatal(e)
	}
	defer model.Close()
	check(model, "GET", "/usage", 403)
	check(model, "POST", "/v1/responses", 204)
	h.Revoke(l.Grant.ID)
	check(l, "GET", "/usage", 401)
	check(model, "POST", "/v1/responses", 204)
	if len(h.Grants()) != 1 {
		t.Fatal("invalid grants")
	}
	code, _ = h.Invite(Scope{Usage: true})
	var i invitation
	b, _ := base64.RawURLEncoding.DecodeString(code)
	json.Unmarshal(b, &i)
	h.mu.Lock()
	o := h.pending[i.Code]
	o.until = time.Now().Add(-time.Minute)
	h.pending[i.Code] = o
	h.mu.Unlock()
	if _, e := Pair(ctx, code); e == nil {
		t.Fatal("expired")
	}
}

func TestGrantLimit(t *testing.T) {
	h, e := Listen("127.0.0.1:0", func(g Grant, w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	raw, e := h.Invite(Scope{Models: []string{"a", "b"}, Limit: 3})
	if e != nil {
		t.Fatal(e)
	}
	l, e := Pair(t.Context(), raw)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	request := func(method, path string) int {
		r, e := l.Do(t.Context(), method, path, nil)
		if e != nil {
			t.Error(e)
			return 0
		}
		r.Body.Close()
		return r.StatusCode
	}
	if request("GET", "/model/status") != 204 {
		t.Fatal("probe")
	}
	results := make(chan int, 16)
	for range 16 {
		go func() { results <- request("POST", "/v1/responses") }()
	}
	count := map[int]int{}
	for range 16 {
		count[<-results]++
	}
	if count[204] != 3 || count[429] != 13 || h.Grants()[0].Used != 3 || request("GET", "/model/status") != 429 {
		t.Fatal(count)
	}
}
