package main

import (
	"bytes"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestCodexAppLifecycle(t *testing.T) {
	for _, src := range []string{"", "model = 'old' # keep\nmodel_provider = 'other'\n[mcp_servers.example]\nmodel='nested'\n"} {
		t.Setenv("CODEX_HOME", t.TempDir())
		d := &Desktop{srv: &http.Server{}, active: 1, address: "127.0.0.1:8080", token: "mock"}
		v, e := d.CodexPreview()
		if e != nil {
			t.Fatal(e)
		}
		if src != "" {
			if e = os.WriteFile(v.Path, []byte(src), 0600); e != nil {
				t.Fatal(e)
			}
			if d.SetCodexApp("demo", v.Revision) == nil {
				t.Fatal("stale preview")
			}
		}
		v, _ = d.CodexPreview()
		if e = d.SetCodexApp("demo", v.Revision); e != nil {
			t.Fatal(e)
		}
		v, e = d.CodexPreview()
		if e != nil || !v.Current {
			t.Fatal("missing connection", e)
		}
		after, _ := os.ReadFile(v.Path)
		if src != "" && !strings.Contains(string(after), "model='nested'") {
			t.Fatal("nested config changed")
		}
		os.WriteFile(v.Path, append(bytes.Clone(after), '\n'), 0600)
		changed, _ := d.CodexPreview()
		if !changed.Conflict || d.SetCodexApp("", changed.Revision) == nil {
			t.Fatal("overwrote external edit")
		}
		os.WriteFile(v.Path, after, 0600)
		if e = d.SetCodexApp("", v.Revision); e != nil {
			t.Fatal(e)
		}
		original, e := os.ReadFile(v.Path)
		if string(original) != src || src == "" && !os.IsNotExist(e) {
			t.Fatal("restore failed")
		}
	}
}
