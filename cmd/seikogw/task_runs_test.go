package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestParallelTaskRuns(t *testing.T) {
	var attempts atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok","role":"assistant"}}],"usage":{"prompt_tokens":4,"completion_tokens":1}}`)
	}))
	defer upstream.Close()
	d, _, model := buddyFixture(t, upstream.URL)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(d.StartUnified(freeCatalogPort(t)))
	a, e := d.CreateRun("same", "codex", model, 20, 0)
	check(e)
	b, e := d.CreateRun("same", "codex", model, 20, 0)
	check(e)
	x, y := d.runs[a].launch, d.runs[b].launch
	if x.token == y.token || x.path == y.path || x.token == d.AccessKey() {
		t.Fatal("shared launcher")
	}
	view, e := d.State()
	check(e)
	data, e := json.Marshal(view)
	check(e)
	if len(view.Runs) != 2 || strings.Contains(string(data), x.token) {
		t.Fatal("invalid state")
	}
	send := func(key, mid string, want int) {
		t.Helper()
		r, e := http.NewRequest("POST", "http://"+d.address+"/v1/chat/completions", strings.NewReader(`{"model":"`+mid+`","messages":[]}`))
		check(e)
		r.Header.Set("Authorization", "Bearer "+key)
		res, e := http.DefaultClient.Do(r)
		check(e)
		defer res.Body.Close()
		io.Copy(io.Discard, res.Body)
		if res.StatusCode != want {
			t.Fatalf("got %d want %d", res.StatusCode, want)
		}
	}
	for range 20 {
		send(x.token, model, 200)
	}
	send(x.token, model, 429)
	send(y.token, model, 200)
	send(d.AccessKey(), model, 200)
	check(d.Reload())
	check(d.ExtendRun(a, 20, 5))
	if d.ExtendRun(a, 20, 5) == nil || d.SetVisible(model, false) == nil {
		t.Fatal("stale change")
	}
	for range 5 {
		send(x.token, model, 200)
	}
	send(x.token, model, 429)
	if d.runs[b].tracker.Current().Used != 1 || d.runs[b].tracker.Current().Limit != 20 {
		t.Fatal("changed sibling")
	}
	check(d.EndRun(a))
	if _, err := os.Stat(x.path); !os.IsNotExist(err) {
		t.Fatal("launcher retained")
	}
	send(x.token, model, 401)
	send(y.token, model, 200)
	send(y.token, "api/1/1/other", 503)
	if attempts.Load() != 28 {
		t.Fatal(attempts.Load())
	}
	check(d.Toggle(1, 1, false))
	if !d.runs[b].launch.Paused {
		t.Fatal("paused")
	}
	d.Stop()
	if _, err := os.Stat(y.access); !os.IsNotExist(err) {
		t.Fatal("access retained")
	}
	rows, e := d.History()
	check(e)
	count := map[string]int{}
	for _, v := range rows {
		if v.Status == 200 {
			count[v.Task.ID]++
		}
	}
	if count[a] != 25 || count[b] != 2 || count[""] != 1 {
		t.Fatal(count)
	}
}
