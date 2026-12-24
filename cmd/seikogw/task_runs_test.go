package main

import (
	"encoding/json"
	"fmt"
	models "github.com/yyy144250/seikogw/internal/catalog"
	"github.com/yyy144250/seikogw/internal/store"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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
	if d.runs[b] == nil {
		t.Fatal("closed sibling")
	}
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
	reopened := &Desktop{}
	for id, want := range map[string]int{a: 25, b: 2} {
		p, err := reopened.Activity(store.ActivityQuery{Task: id})
		check(err)
		if p.Successful != want || p.Totals.Input != int64(want)*4 || p.Totals.Output != int64(want) {
			t.Fatalf("unexpected persisted usage: %+v", p.Totals)
		}
		for _, r := range p.Rows {
			if r.Task.ID != id {
				t.Fatal("cross-task record")
			}
		}
	}
	closed, err := reopened.RunHistory()
	check(err)
	if len(closed) != 2 {
		t.Fatal("missing entry snapshots", len(closed))
	}

}

func TestConcurrentTaskSettlement(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			close(entered)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok","role":"assistant"}}],"usage":{"prompt_tokens":4,"completion_tokens":1}}`)
	}))
	defer upstream.Close()
	d, _, model := buddyFixture(t, upstream.URL)
	if e := d.StartUnified(freeCatalogPort(t)); e != nil {
		t.Fatal(e)
	}
	if _, err := d.CreateRun("unpriced", "codex", model, 3, 1); err == nil {
		t.Fatal("accepted missing price")
	}
	if err := d.SetModelPrice(model, models.Price{Input: 2, Output: 4}, false); err != nil {
		t.Fatal(err)
	}
	start := func() string {
		id, e := d.CreateRun("parallel", "codex", model, 3, 1)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	a, b := start(), start()
	address := d.address
	keyA, keyB := d.runs[a].launch.token, d.runs[b].launch.token
	send := func(key string) int {
		c := http.Client{Timeout: 5 * time.Second}
		req, err := http.NewRequest("POST", "http://"+address+"/v1/chat/completions", strings.NewReader(`{"model":"`+model+`","messages":[]}`))
		if err != nil {
			return -1
		}
		req.Header.Set("Authorization", "Bearer "+key)
		res, err := c.Do(req)
		if err != nil {
			return -1
		}
		defer res.Body.Close()
		io.Copy(io.Discard, res.Body)
		return res.StatusCode
	}
	pending := make(chan int, 1)
	unlock := sync.OnceFunc(func() { close(release) })
	defer unlock()
	go func() { pending <- send(keyA) }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("first request not admitted")
	}
	if send(keyA) != 429 || send(keyB) != 200 {
		t.Fatal("budget reservation leaked across runners")
	}
	if d.runs[b].tracker.Current().Spent <= 0 || d.runs[a].tracker.Current().Spent != 0 {
		t.Fatal("charge attribution")
	}
	if e := d.EndRun(a); e != nil {
		t.Fatal(e)
	}
	unlock()
	if <-pending != 200 {
		t.Fatal("ending the task interrupted an accepted request")
	}
	d.Stop()
	rows, e := d.History()
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range rows {
		if v.Task.ID == a && v.Status == 200 {
			return
		}
	}
	t.Fatal("late settlement lost")
}

func TestRunHistory(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	if e := d.StartUnified(freeCatalogPort(t)); e != nil {
		t.Fatal(e)
	}
	id, e := d.CreateRun("history", "codex", model, 3, 0)
	if e != nil {
		t.Fatal(e)
	}
	l := d.runs[id].launch
	if e = d.EndRun(id); e != nil {
		t.Fatal(e)
	}
	rows, e := new(Desktop).RunHistory()
	if e != nil || len(rows) != 1 || rows[0].Task.ID != id {
		t.Fatal(e)
	}
	data, _ := json.Marshal(rows)
	for _, s := range []string{l.token, l.path, l.access} {
		if strings.Contains(string(data), s) {
			t.Fatal("leaked launcher")
		}
	}
}
