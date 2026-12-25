package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openManager(t *testing.T, file string) *Manager {
	t.Helper()
	m, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m
}

func register(t *testing.T, m *Manager, dir string) Info {
	t.Helper()
	p, err := m.Preview(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.Register(dir, p.Digest); err != nil {
		t.Fatal(err)
	}
	return p
}

func managerFile(t *testing.T) string { return filepath.Join(t.TempDir(), "local", "extensions.json") }

func TestRegistryLifecycle(t *testing.T) {
	file := managerFile(t)
	dir := makePage(t)
	m := openManager(t, file)
	preview, err := m.Preview(dir)
	if err != nil || len(m.List()) != 0 {
		t.Fatal(preview, err)
	}
	put(t, dir, "dist/assets/app-ak3c9.js", "foo")
	if err = m.Register(dir, preview.Digest); !errors.Is(err, errChanged) {
		t.Fatal("stale preview", err)
	}
	p := register(t, m, dir)
	if m.List()[0].State != Disabled {
		t.Fatal("auto activation")
	}
	if err = m.Register(makePage(t), p.Digest); err == nil {
		t.Fatal("duplicate id")
	}
	if err = m.Enable(p.ID, p.Digest, []string{UsageSummary}); err != nil {
		t.Fatal(err)
	}
	m.List()[0].Grants[0] = "fake"
	m.List()[0].Contributes.Pages[0].Entry = "other"
	if i := m.List()[0]; i.Grants[0] != UsageSummary || i.Contributes.Pages[0].Entry != "dist/index.html" {
		t.Fatal("leaked slices")
	}
	m.Close()
	if err = m.Reload(p.ID); !errors.Is(err, errClosed) {
		t.Fatal(err)
	}
	m = openManager(t, file)
	if i := m.List()[0]; i.State != Active || len(i.Grants) != 1 || i.Grants[0] != UsageSummary {
		t.Fatal(i)
	}
	if err = m.Reload(p.ID); err != nil || m.List()[0].State != Active {
		t.Fatal(err)
	}
	put(t, dir, "dist/assets/app-ak3c9.js", "bar")
	if err = m.Reload(p.ID); err != nil || m.List()[0].State != Disabled || len(m.List()[0].Grants) != 0 {
		t.Fatal(err)
	}
	if err = m.Enable(p.ID, p.Digest, nil); !errors.Is(err, errChanged) {
		t.Fatal("stale digest", err)
	}
	if err = m.Enable(p.ID, m.List()[0].Digest, nil); err != nil {
		t.Fatal(err)
	}
	if err = m.Disable(p.ID); err != nil || m.List()[0].State != Disabled {
		t.Fatal(err)
	}
	if err = m.Uninstall(p.ID); err != nil || len(m.List()) != 0 {
		t.Fatal(err)
	}
	if _, err = discover(dir); err != nil {
		t.Fatal("removed source", err)
	}
	if len(openManager(t, file).List()) != 0 {
		t.Fatal("retained registration")
	}
}

func TestRecovery(t *testing.T) {
	file := managerFile(t)
	a, b := makePage(t), t.TempDir()
	put(t, b, ManifestFile, actionManifest)
	put(t, b, "issue.md", "issue summary {{evidence}}")
	m := openManager(t, file)
	pa, pb := register(t, m, a), register(t, m, b)
	if err := m.Enable(pb.ID, pb.Digest, pb.Permissions); err != nil {
		t.Fatal(err)
	}
	put(t, a, ManifestFile, strings.Replace(goodManifest, "1.0.0", "1.0.1", 1))
	if err := m.Enable(pa.ID, pa.Digest, nil); !errors.Is(err, errChanged) {
		t.Fatal("changed before enable", err)
	}
	m.Close()
	for _, s := range []struct{ state, data string }{
		{Incompatible, strings.Replace(goodManifest, `"apiVersion":1`, `"apiVersion":2`, 1)},
		{Failed, "{"},
		{Failed, strings.Replace(goodManifest, "example.usage-insights", "other", 1)},
		{Disabled, goodManifest},
	} {
		put(t, a, ManifestFile, s.data)
		m = openManager(t, file)
		if l := m.List(); len(l) != 2 || l[0].State != Active || l[1].State != s.state {
			t.Fatal(l)
		}
		m.Close()
	}
	if err := os.Rename(a, filepath.Join(t.TempDir(), "moved")); err != nil {
		t.Fatal(err)
	}
	m = openManager(t, file)
	if m.List()[1].State != Unavailable {
		t.Fatal(m.List())
	}
	if err := m.Uninstall(pa.ID); err != nil {
		t.Fatal(err)
	}
}

func TestSaveConflictAndConcurrency(t *testing.T) {
	file := managerFile(t)
	m := openManager(t, file)
	dir := makePage(t)
	p := register(t, m, dir)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for _, fn := range []func() error{
				func() error { return m.Enable(p.ID, p.Digest, p.Permissions) },
				func() error { return m.Reload(p.ID) },
				func() error { return m.Disable(p.ID) },
			} {
				if err := fn(); err != nil {
					t.Error(err)
				}
				if len(m.List()) != 1 {
					t.Error("entries changed")
				}
			}
		})
	}
	wg.Wait()
	if err := os.Rename(file, file+".bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file, 0700); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(p.ID); !errors.Is(err, errRegistry) || len(m.List()) != 1 {
		t.Fatal("rollback failed", err)
	}
}
