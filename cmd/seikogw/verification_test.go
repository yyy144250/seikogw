package main

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestVerifyAfterSwitch exercises the shared desktop listener, launcher grants,
// a real SSE response, async journal, restart and a follow-up across pages.
func TestVerifyAfterSwitch(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"hi\"}\n\n")
		w.(http.Flusher).Flush()
		if !strings.Contains(string(b), "cut") {
			fmt.Fprint(w, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n")
		}
	}))
	defer u.Close()
	d, _, model := buddyFixture(t, u.URL)
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	install := func() string {
		if _, err := d.Connect("codex", model); err != nil {
			t.Fatal(err)
		}
		key, err := os.ReadFile(d.launch["codex"].access)
		if err != nil {
			t.Fatal(err)
		}
		return string(key)
	}
	old, current := install(), install()
	address := d.address
	send := func(k, input string) string {
		r, err := http.NewRequest("POST", "http://"+address+"/v1/responses", strings.NewReader(fmt.Sprintf(`{"model":%q,"input":%q,"stream":true,"reasoning":{"effort":"high"}}`, model, input)))
		if err != nil {
			t.Error(err)
			return ""
		}
		r.Header.Set("Authorization", "Bearer "+k)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Error(err)
			return ""
		}
		defer res.Body.Close()
		_, err = io.Copy(io.Discard, res.Body)
		if err != nil || res.StatusCode != 200 {
			t.Error(res.StatusCode, err)
		}
		return res.Header.Get("X-Seiko-Request-ID")
	}
	var first string
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); send(old, "ok") }()
	go func() { defer wg.Done(); first = send(current, "cut") }()
	wg.Wait()
	latest := func(id, state string) {
		t.Helper()
		end := time.Now().Add(2 * time.Second)
		for time.Now().Before(end) {
			v, err := d.State()
			if err != nil {
				t.Fatal(err)
			}
			l := v.Clients["codex"].Latest
			if l != nil && l.ID == id && l.Outcome == state {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("unexpected launcher result", state)
	}
	if first == "" {
		t.Fatal("no request id")
	}
	latest(first, "unknown")
	time.Sleep(5 * time.Millisecond)
	fixed := send(current, "ok")
	latest(fixed, "success")
	d.Stop()
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	for i := range 1010 {
		j.Record(insight.Event{ID: fmt.Sprint(i), At: time.Now().UnixMilli(), Client: "claude", Model: "other", Status: 200})
	}
	j.Close()
	fresh := new(Desktop)
	original, err := fresh.Activity(store.ActivityQuery{Outcome: "unknown"})
	if err != nil || original.Count != 1 || len(original.Rows) != 1 || original.Rows[0].ID != first || original.Rows[0].Status != 200 || original.Rows[0].StreamEnd != insight.MissingEnd {
		t.Fatal("unexpected filtered request", err, original.Count)
	}
	p, err := fresh.Activity(store.ActivityQuery{})
	if err != nil || p.Count != 1013 || p.Unconfirmed != 1 || p.Successful != 1012 {
		t.Fatal(err, p.Count, p.Successful, p.Unconfirmed)
	}
	f, err := fresh.FollowUp(first)
	if err != nil || f.State != "completed" || f.Later == nil || f.Later.ID != fixed || f.Later.Known {
		t.Fatal(err, f)
	}
}
