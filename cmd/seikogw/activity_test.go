package main

import (
	"fmt"
	"github.com/yyy144250/seikogw/internal/store"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestActivityClients(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":7,"completion_tokens":3}}`)
	}))
	defer upstream.Close()
	d, _, m := buddyFixture(t, upstream.URL)
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	clients := map[string]string{"codex": m, "claude": "api/1/1/other"}
	var wg sync.WaitGroup
	send := func(key, model string) {
		defer wg.Done()
		r, _ := http.NewRequest("POST", "http://"+d.address+"/v1/chat/completions", strings.NewReader(`{"model":"`+model+`","messages":[]}`))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("X-Client", "fake")
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Error(err)
			return
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Error(res.StatusCode)
		}
	}
	for id, model := range clients {
		if _, err := d.Connect(id, model); err != nil {
			t.Fatal(err)
		}
		k, err := os.ReadFile(d.launch[id].access)
		if err != nil || string(k) == d.AccessKey() {
			t.Fatal("launcher identity")
		}
		wg.Add(1)
		go send(string(k), model)
	}
	wg.Add(1)
	send(d.AccessKey(), m)
	wg.Wait()
	d.Stop()
	for id, model := range clients {
		p, err := d.Activity(store.ActivityQuery{Client: id})
		if err != nil || p.Count != 1 || p.Rows[0].Model != model || p.Totals.Input != 7 {
			t.Fatal(id, err, p.Count)
		}
	}
	p, err := d.Activity(store.ActivityQuery{Shared: true})
	if err != nil || p.Count != 1 {
		t.Fatal(err, p.Count)
	}
	v, err := d.Overview(0, 0)
	if err != nil || v.Today.Count != 3 {
		t.Fatal(err)
	}
	if x, err := d.Overview(v.Today.Snapshot, v.Day); err != nil || x != nil {
		t.Fatal(err)
	}
}
