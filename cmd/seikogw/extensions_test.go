package main

import (
	"github.com/yyy144250/seikogw/internal/extensions"
	"os"
	"path/filepath"
	"testing"
)

func testExtension(t *testing.T) (*Desktop, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(t.TempDir(), "plugins.json")
	d := new(Desktop)
	m, err := extensions.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.ext.registry = m
	d.ext.choose = func() (string, error) { return dir, nil }
	t.Cleanup(d.ext.shutdown)
	if err = os.Mkdir(filepath.Join(dir, "dist"), 0700); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"seikogw.extension.json": `{"id":"example.test","apiVersion":1,"version":"1.0.0","name":"示例","description":"本地测试","author":"Seiko","permissions":["usage:read-summary","usage:read-cost"],"contributes":{"pages":[{"id":"overview","title":"统计","entry":"dist/index.html"}]}}`,
		"dist/index.html":        `<!doctype html><div id="root"></div><script type="module" src="./app.js"></script>`,
		"dist/app.js":            "void 0;"} {
		if err = os.WriteFile(filepath.Join(dir, k), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return d, dir
}
func TestExtensionPicker(t *testing.T) {
	d, path := testExtension(t)
	info, err := d.PickExtension()
	if err != nil {
		t.Fatal(err)
	}
	if d.RegisterExtension("stale") == nil || d.RegisterExtension(info.Digest) == nil {
		t.Fatal("stale preview")
	}
	info, err = d.PickExtension()
	if err != nil {
		t.Fatal(err)
	}
	if err = d.RegisterExtension(info.Digest); err != nil {
		t.Fatal(err)
	}
	if list, err := d.Extensions(); err != nil || len(list) != 1 || list[0].State != "disabled" {
		t.Fatal(list, err)
	}
	if d.ChangeExtension(info.ID, "enable") == nil {
		t.Fatal("implicit grant")
	}
	if err = d.ChangeExtension(info.ID, "uninstall"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(path, "dist/app.js")); err != nil {
		t.Fatal(err)
	}
	d.ext.choose = func() (string, error) { return "", nil }
	if p, e := d.PickExtension(); p != nil || e != nil {
		t.Fatal("cancel", e)
	}
}

func TestExtensionConsent(t *testing.T) {
	d, _ := testExtension(t)
	p, err := d.PickExtension()
	if err != nil || d.RegisterExtension(p.Digest) != nil {
		t.Fatal(err)
	}
	if d.EnableExtension(p.ID, p.Digest, []string{extensions.UsageCost}) == nil {
		t.Fatal("orphan cost grant")
	}
	if err := d.EnableExtension(p.ID, p.Digest, []string{extensions.UsageSummary}); err != nil {
		t.Fatal(err)
	}
	lease, err := d.ext.registry.Start(p.ID, "overview")
	if err != nil || d.ext.registry.Allowed(lease.Token, extensions.UsageCost) {
		t.Fatal(err)
	}
	if err := d.ChangeExtension(p.ID, "disable"); err != nil || d.ext.registry.Allowed(lease.Token, "") {
		t.Fatal(err)
	}
}
