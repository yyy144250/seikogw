package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Simulate an external terminal using the actual command copied from RunCenter.
// The shim only returns its working directory and a boolean, never the key.
func TestExternalTerminal(t *testing.T) {
	d, _, model := buddyFixture(t, "http://127.0.0.1:12345")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(d.StartUnified(freeCatalogPort(t)))
	bin := t.TempDir()
	must(os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\nset -eu\ntest -n \"$SEIKO_CLIENT_KEY\"\npwd -P\n"), 0700))
	for range 2 {
		id, e := d.CreateRun("external", "codex", model, 2, 0)
		must(e)
		l := d.runs[id].launch
		dir, e := filepath.EvalSymlinks(t.TempDir())
		must(e)
		run := func() ([]byte, error) {
			cmd := exec.Command("/bin/sh", "-c", l.Command)
			cmd.Env = []string{"HOME=" + dir, "PATH=" + bin + ":/usr/bin:/bin"}
			cmd.Dir = dir
			return cmd.Output()
		}
		b, e := run()
		must(e)
		if strings.TrimSpace(string(b)) != dir || strings.Contains(l.Command, l.token) || d.runs[id].tracker.Current().Used != 0 {
			t.Fatal("unexpected context or usage")
		}
		must(d.EndRun(id))
		if _, e = run(); e == nil {
			t.Fatal("ended command still active")
		}
	}
}
