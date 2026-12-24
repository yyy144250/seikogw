package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestTaskCard(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(d.StartUnified(freeCatalogPort(t)))
	a, e := d.CreateRun("task A", "codex", model, 20, 0)
	check(e)
	b, e := d.CreateRun("task B", "codex", model, 20, 0)
	check(e)
	link, e := d.TaskCard(a)
	check(e)
	u, e := url.Parse(link)
	check(e)
	if u.Hostname() != "127.0.0.1" {
		t.Fatal("not loopback")
	}
	call := func(link, method string) int {
		addr, e := url.Parse(link)
		if e != nil {
			return -1
		}
		r, e := http.NewRequest(method, "http://"+addr.Host+"/task", nil)
		if e != nil {
			return -1
		}
		r.Header.Set("Authorization", "Bearer "+addr.Fragment)
		c := http.Client{Timeout: 2 * time.Second}
		res, e := c.Do(r)
		if e != nil {
			return -1
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode == 200 && (!strings.Contains(string(body), "task A") || strings.Contains(string(body), "task B") || !strings.Contains(string(body), "Approval") || !strings.Contains(string(body), "Tokens") || strings.Contains(string(body), "Command")) {
			return -2
		}
		return res.StatusCode
	}
	if call(link+"x", "POST") != 401 || call(link, "GET") != 200 {
		t.Fatal("scope")
	}
	done := make(chan int, 2)
	for range 2 {
		go func() { done <- call(link, "POST") }()
	}
	if <-done != 200 || <-done != 200 {
		t.Fatal("no receipt")
	}
	if d.runs[a].tracker.Current().Limit != 25 || d.runs[b].tracker.Current().Limit != 20 {
		t.Fatal("duplicate or wrong task")
	}
	old, e := d.TaskCard(a)
	check(e)
	check(d.ExtendRun(a, 25, 5))
	if call(old, "POST") != 409 {
		t.Fatal("stale")
	}
	d.mu.Lock()
	d.runs[a].card.expires = time.Now().Add(-time.Minute)
	d.mu.Unlock()
	if call(old, "POST") != 410 {
		t.Fatal("expired")
	}
	check(d.EndRun(a))
	if call(old, "GET") == 200 {
		t.Fatal("still active")
	}
}
