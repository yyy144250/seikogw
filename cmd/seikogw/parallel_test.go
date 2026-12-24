package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestParallelChecks(t *testing.T) {
	checkPair(t, "http://127.0.0.1:12345", false)
}
func TestCodexPair(t *testing.T) {
	if os.Getenv("SEIKO_ACCEPT_CODEX") != "1" {
		t.Skip("real CLI with local mock")
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" || r.Header.Get("Authorization") != "Bearer fake" {
			http.Error(w, "unexpected", 400)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: "+`{"type":"response.created","response":{"id":"resp_test","status":"in_progress","output":[]}}`+"\n\n"+
			"data: "+`{"type":"response.output_item.done","output_index":0,"item":{"type":"message","role":"assistant","id":"msg_test","status":"completed","content":[{"type":"output_text","text":"PASS\nevidence"}]}}`+"\n\n"+
			"data: "+`{"type":"response.completed","response":{"id":"resp_test","status":"completed","output":[],"usage":{"input_tokens":5,"output_tokens":2,"total_tokens":7}}}`+"\n\n")
	}))
	defer up.Close()
	checkPair(t, up.URL, true)
}
func checkPair(t *testing.T, url string, real bool) {
	d, _, model := buddyFixture(t, url)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	repo := t.TempDir()
	must(exec.Command("git", "init", "-q", repo).Run())
	must(exec.Command("git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "base").Run())
	d.chooseRepo = func() (string, error) { return repo, nil }
	must(d.StartUnified(freeCatalogPort(t)))
	a, e := d.CreateRun("test", "codex", model, 3, 0)
	must(e)
	b, e := d.CreateRun("review", "codex", model, 4, 0)
	must(e)
	must(d.StartHandoff(a, b))
	h := d.runs[a].handoff
	if !real {
		barrier := t.TempDir()
		for i, id := range []string{a, b} {
			l := &d.runs[id].launch
			l.content = []byte("#!/bin/sh\nset -eu\ntouch " + quote(barrier+"/"+id) + "\nfor i in $(seq 1 100); do if [ -f " + quote(barrier+"/"+[]string{b, a}[i]) + " ]; then echo PASS; echo evidence; exit 0; fi; sleep 0.02; done; exit 1\n")
			must(os.WriteFile(l.path, l.content, 0700))
		}
	}
	must(d.ParallelChecks(h.ID, false))
	if d.ParallelChecks(h.ID, false) == nil {
		t.Fatal("duplicate")
	}
	for range 3000 {
		d.mu.Lock()
		snap := *h
		d.mu.Unlock()
		if !snap.Running {
			if snap.Test.Suggestion != "建议通过" || snap.Review.Evidence != "evidence" || snap.Test.Result != "" {
				t.Fatal(snap)
			}
			if snap.Status != "已完成执行，请核对结果" {
				t.Fatal(snap.Status)
			}
			if real {
				for _, id := range []string{a, b} {
					if used := d.runs[id].tracker.Current().Used; used != 1 {
						t.Fatalf("expected one request per worker, got %d", used)
					}
				}
			}
			must(d.ReportCheck(h.ID, a, "pass", "confirmed test"))
			must(d.ReportCheck(h.ID, b, "pass", "confirmed review"))
			must(d.AcceptHandoff(h.ID))
			must(d.EndRun(a))
			must(d.EndRun(b))
			rows, e := d.RunHistory()
			must(e)
			if len(rows) != 2 {
				t.Fatal("missing history")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestIncompleteAdvice(t *testing.T) {
	for _, s := range []string{"PASS", "success", "FAIL", "PASSING\ntext"} {
		var o reviewOutput
		o.Write([]byte(s))
		if v, _ := checkAdvice(o, false); v != "需人工复核" {
			t.Fatal(v)
		}
	}
}
