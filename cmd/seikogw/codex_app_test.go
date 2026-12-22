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
		os.WriteFile(v.Path, bytes.Replace(after, []byte("demo"), []byte("changed"), 1), 0600)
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

func TestCodexAppMerge(t *testing.T) {
	for _, src := range []string{"", "model = 'old' # keep\nmodel_provider = 'other'\n[env]\naudio='gone'\n"} {
		t.Setenv("CODEX_HOME", t.TempDir())
		d := &Desktop{srv: &http.Server{}, active: 1, address: "127.0.0.1:8080", token: "mock"}
		v, _ := d.CodexPreview()
		write := func(data string) {
			t.Helper()
			if err := os.WriteFile(v.Path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if src != "" {
			write(src)
		}
		v, _ = d.CodexPreview()
		if err := d.SetCodexApp("demo", v.Revision); err != nil {
			t.Fatal(err)
		}
		before, _ := d.CodexPreview()
		data, _ := os.ReadFile(v.Path)
		edited := strings.Replace(string(data), "audio='gone'", "", 1) + "\n# new\n[projects.test]\nmodel='nested'\n"
		for _, bad := range []string{strings.Replace(edited, d.codexBinding.Token(), "other", 1), strings.Replace(edited, "responses", "chat", 1), edited + "invalid ="} {
			write(bad)
			view, _ := d.CodexPreview()
			if !view.Conflict || d.SetCodexApp("", view.Revision) == nil {
				t.Fatal("missing conflict")
			}
		}
		write(edited)
		if d.SetCodexApp("", before.Revision) == nil {
			t.Fatal("stale preview")
		}
		d.codexBinding.Bind("", "")
		view, _ := d.CodexPreview()
		if view.Conflict || view.Current {
			t.Fatal("unexpected preview")
		}
		if err := d.SetCodexApp("", view.Revision); err != nil {
			t.Fatal(err)
		}
		f, err := appLoad()
		if err != nil || f.saved != nil || !bytes.Contains(f.data, []byte("# new\n[projects.test]\nmodel='nested'")) || bytes.Contains(f.data, []byte("audio")) || bytes.Contains(f.data, []byte("seikogw")) || src != "" && !bytes.Contains(f.data, []byte("model = 'old' # keep\nmodel_provider = 'other'")) {
			t.Fatalf("merge failed %q", f.data)
		}
	}
}

func TestPreviewOriginalFields(t *testing.T) {
	src := []byte("model='old'\nmodel_provider='demo'\n[mcp_servers.sample]\ncommand='private'\n")
	f := appFiles{data: src}
	v := f.preview("", "")
	if v.OriginalModel != "old" || v.OriginalProvider != "demo" {
		t.Fatal(v)
	}
	f.saved = &appBackup{Original: src, Model: "new"}
	f.data = nil
	if f.preview("", "").OriginalModel != "old" {
		t.Fatal("missing restore preview")
	}
}
