package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDesktopCodexBackupLifecycle(t *testing.T) {
	tempDB(t)
	t.Setenv("HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte("model = 'private-test-model'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d := &Desktop{srv: &http.Server{}, route: unifiedRoute, address: "127.0.0.1:8080", token: "private-test-token"}
	preview, err := d.CodexPreview()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetCodexLogin(nil, preview.Revision, true); err != nil {
		t.Fatal(err)
	}
	token := d.codexBinding.Token()
	check := func(d *Desktop, backup, active bool) {
		t.Helper()
		v, err := d.State()
		if err != nil {
			t.Fatal(err)
		}
		wantRoutes := 0
		if active {
			wantRoutes = 1
		}
		if v.CodexBackupPresent != backup || v.Running != active || slices.Contains(v.Managed, "codex-app") != active || v.Active != wantRoutes {
			t.Fatalf("backup=%t running=%t managed=%v active=%d", v.CodexBackupPresent, v.Running, v.Managed, v.Active)
		}
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{home, "private-test-model", "private-test-token", token} {
			if strings.Contains(string(b), private) {
				t.Fatal("state exposed a Codex path, model or credential")
			}
		}
	}
	check(d, true, true)
	if err := d.StopWithReport(); err != nil {
		t.Fatal(err)
	}
	check(d, true, false)
	reopened := new(Desktop)
	check(reopened, true, false)
	preview, err = reopened.CodexPreview()
	if err != nil || !preview.Connected || preview.Current {
		t.Fatal("expected saved configuration without an active binding", err)
	}
	if err := reopened.SetCodexApp("", preview.Revision); err != nil {
		t.Fatal(err)
	}
	check(reopened, false, false)
}

func TestDesktopCodexBackupMetadata(t *testing.T) {
	tempDB(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", "")
	dir := filepath.Join(home, ".codex")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "seikogw-backup.json")
	if err := os.WriteFile(path, []byte("invalid backup"), 0600); err != nil {
		t.Fatal(err)
	}
	if codexBackupPresent() {
		t.Fatal("isolated database detected a default Codex profile")
	}
	t.Setenv("CODEX_HOME", dir)
	v, err := new(Desktop).State()
	if err != nil || !v.CodexBackupPresent || v.Running || len(v.Managed) != 0 || v.Active != 0 {
		t.Fatal("a backup file alone must not imply a managed client or active route", err)
	}
	t.Setenv("CODEX_HOME", "")
	t.Setenv("SEIKOGW_DB_PATH", "")
	if !codexBackupPresent() {
		t.Fatal("default desktop did not detect the backup")
	}
	t.Setenv("CODEX_HOME", ".codex")
	if codexBackupPresent() {
		t.Fatal("relative Codex directory accepted")
	}
	linkDir := t.TempDir()
	t.Setenv("CODEX_HOME", linkDir)
	if err := os.Symlink(path, filepath.Join(linkDir, "seikogw-backup.json")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if codexBackupPresent() {
		t.Fatal("followed backup symlink")
	}
}
