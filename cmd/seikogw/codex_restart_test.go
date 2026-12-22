package main

import "testing"

func TestRestartCodexGuard(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	d := new(Desktop)
	v, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	fake := func() error { calls++; return nil }
	if d.restartCodex("old", fake) == nil || calls != 0 {
		t.Fatal("stale preview")
	}
	if d.restartCodex(v.Revision, fake) != nil || calls != 1 {
		t.Fatal("restart not requested")
	}
}
