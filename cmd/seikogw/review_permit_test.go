package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestReviewPermit(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	must(exec.Command("git", "init", "-q", dir).Run())
	must(exec.Command("git", "-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--allow-empty", "-qm", "init").Run())
	d.chooseRepo = func() (string, error) { return dir, nil }
	must(d.StartUnified(freeCatalogPort(t)))
	must(d.StartSharing("127.0.0.1"))
	defer d.StopSharing()
	id, e := d.CreateRun("review", "codex", model, 5, 0)
	must(e)
	other, e := d.CreateRun("other", "codex", model, 0, 0)
	must(e)
	if _, e = d.ReviewInvitation(other); e == nil {
		t.Fatal("unbounded")
	}
	raw, e := d.ReviewInvitation(id)
	must(e)
	b := new(Desktop)
	must(b.PairReview(raw))
	grant := d.Devices().Granted[0]
	rows, e := b.PeerTasks(grant)
	must(e)
	if len(rows) != 1 || rows[0].ID != id {
		t.Fatal(rows)
	}
	_, e = d.ReviewInvitation(id)
	must(e)
	rows, e = b.PeerTasks(grant)
	must(e)
	if len(rows) != 0 {
		t.Fatal("obsolete review")
	}
	raw, e = d.ReviewInvitation(id)
	must(e)
	must(b.PairReview(raw))
	for _, g := range d.devices.host.Grants() {
		if g.Scope.Review == d.runs[id].review.ID {
			grant = g.ID
		}
	}
	l := &d.runs[id].launch
	l.content = []byte("#!/bin/sh\nexec sleep 30\n")
	must(os.WriteFile(l.path, l.content, 0700))
	must(b.PeerReview(grant, true))
	if b.PeerReview(grant, true) == nil {
		t.Fatal("double launch")
	}
	must(b.PeerReview(grant, false))
	for range 100 {
		rows, e = b.PeerTasks(grant)
		must(e)
		if rows[0].Review == "已停止" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("did not stop")
}

func TestReviewOutput(t *testing.T) {
	var o reviewOutput
	if n, e := o.Write(make([]byte, 9000)); n != 9000 || e != nil || o.buf.Len() != 8192 || !o.truncated {
		t.Fatal(n, e, o.buf.Len())
	}
}
