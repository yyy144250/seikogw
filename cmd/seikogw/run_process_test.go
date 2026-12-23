package main

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMonitoredLauncher(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(d.StartUnified(freeCatalogPort(t)))
	id, e := d.CreateRun("processes", "codex", model, 3, 0)
	check(e)
	l := d.runs[id].launch
	dir := filepath.Dir(l.path)
	bin := t.TempDir()
	check(os.WriteFile(filepath.Join(bin, "codex"), []byte(`#!/bin/sh
set -eu
: > "$SEIKOGW_APPROVAL_MARKER"
echo ready
read -r result
exit "$result"
`), 0700))
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	start := func() func(string) error {
		cmd := exec.CommandContext(ctx, l.path)
		stdin, e := cmd.StdinPipe()
		check(e)
		out, e := cmd.StdoutPipe()
		check(e)
		check(cmd.Start())
		_, e = bufio.NewReader(out).ReadString('\n')
		check(e)
		return func(code string) error {
			_, e := stdin.Write([]byte(code + "\n"))
			check(e)
			stdin.Close()
			return cmd.Wait()
		}
	}
	a, b := start(), start()
	if v := processView(dir); v.Approval != 2 {
		t.Fatal(v)
	}
	check(a("0"))
	if e := b("7"); e == nil || e.(*exec.ExitError).ExitCode() != 7 {
		t.Fatal(e)
	}
	check(os.Mkdir(filepath.Join(dir, "session-99999999-stale"), 0700))
	v, e := d.State()
	check(e)
	if status := v.Runs[0].Process; status.Exited != 1 || status.Failed != 1 || status.Unknown != 1 || status.Approval != 0 {
		t.Fatal(status)
	}
	check(d.EndRun(id))
	if _, e := os.Stat(dir); !os.IsNotExist(e) {
		t.Fatal("session files remained")
	}
}
