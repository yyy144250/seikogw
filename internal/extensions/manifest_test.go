package extensions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodManifest = `{
 "id":"example.usage-insights","name":"用量洞察","version":"1.0.0","apiVersion":1,
 "description":"展示本机用量","author":"Seiko","engines":{"seikogw":">=0.1.0"},
 "permissions":["usage:read-summary","usage:read-cost"],
 "contributes":{
  "pages":[{"id":"overview","title":"用量洞察","entry":"dist/index.html"}],
  "commands":[{"id":"open","title":"打开用量洞察","page":"overview"}]
 }
}`
const actionManifest = `{
 "id":"example.issue","name":"报告","version":"1.0.0","apiVersion":1,
 "description":"工单","author":"Seiko","permissions":["request:read-selected"],
 "contributes":{"actions":[{"id":"issue","title":"报告","location":"request.detail","template":"issue.md"}]}
}`
const goodHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="UTF-8" />
<title>示例</title><script type="module" crossorigin src="./assets/app-ak3c9.js"></script>
<link rel="stylesheet" crossorigin href="./assets/app-B3_7.css">
</head><body><div id="root"></div></body></html>`

func put(t *testing.T, dir, name, body string) {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
func makePage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, ManifestFile, goodManifest)
	put(t, dir, "dist/index.html", goodHTML)
	put(t, dir, "dist/assets/app-ak3c9.js", "export const sample = true")
	put(t, dir, "dist/assets/app-B3_7.css", "body{}")
	return dir
}

func TestManifestContract(t *testing.T) {
	for _, x := range [][2]string{
		{"1.0.0", "1.0"}, {"1.0.0", "1.xx.2"}, {`"apiVersion":1`, `"apiVersion":0`},
		{`"id":`, `"ID":"a","id":`}, {`"name":`, `"name":"other","name":`},
		{"author", "owner"}, {"Seiko", "Seiko\u200f"}, {"Seiko", strings.Repeat("x", 120)},
		{"example.usage-insights", "../x"}, {"usage:read-summary", "storage:read"}, {"usage:read-cost", "usage:read-summary"},
		{`"usage:read-summary",`, ""}, {"dist/index.html", "../outside.html"}, {"dist/index.html", "dist/../index.html"},
		{`"page":"overview"`, `"page":"unknown"`}, {`"pages":[`, `"pages":[{"id":"overview","title":"a","entry":"dist/a.html"},`},
		{`"commands":[`, `"commands":[{"id":"open","title":"a","page":"overview"},`},
	} {
		s := strings.Replace(goodManifest, x[0], x[1], 1)
		if _, err := parseManifest([]byte(s)); err == nil {
			t.Errorf("accepted %q", x)
		}
	}
	for _, x := range []string{strings.Replace(goodManifest, "0.1.0", "5.0.0", 1), strings.Replace(goodManifest, `"apiVersion":1`, `"apiVersion":2`, 1)} {
		if _, err := parseManifest([]byte(x)); !errors.Is(err, ErrIncompatible) {
			t.Errorf("compat: %v", err)
		}
	}
	for _, x := range []string{strings.Replace(actionManifest, "issue.md", "../outside.md", 1), strings.Replace(actionManifest, "request.detail", "shell", 1), goodManifest + "{}", goodManifest + " null"} {
		if _, err := parseManifest([]byte(x)); err == nil {
			t.Errorf("accepted invalid action or trailing input")
		}
	}
}

func TestDiscover(t *testing.T) {
	dir := makePage(t)
	s, err := discover(dir)
	if err != nil || s.manifest.ID != "example.usage-insights" || s.pages["overview"].css != "body{}" || len(s.digest) != 64 {
		t.Fatal(s, err)
	}
	put(t, dir, "dist/assets/app-ak3c9.js", "new bundle")
	changed, err := discover(dir)
	if err != nil || changed.digest == s.digest || s.pages["overview"].js != "export const sample = true" {
		t.Fatal("not a stable snapshot", err)
	}
	put(t, dir, ManifestFile, actionManifest)
	if _, err := discover(dir); err == nil {
		t.Fatal("missing template")
	}
	for _, invalid := range []string{"no evidence", "{{evidence}}{{evidence}}", "{{request}} {{evidence}}", "\u202e{{evidence}}"} {
		put(t, dir, "issue.md", invalid)
		if _, err := discover(dir); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
	put(t, dir, "issue.md", "sample {{evidence}}")
	report, err := discover(dir)
	if err != nil || report.actions["issue"] != "sample {{evidence}}" || len(report.pages) > 0 {
		t.Fatal(report, err)
	}
}

func TestDiscoverRejectsResources(t *testing.T) {
	for _, v := range []string{"../x.js", "/tmp/app.js", "http://example/app.js", "./%2E%2E/a.js", "a.js?x", "a\\a.js", "x.css", "a/../b.js"} {
		if _, _, err := references([]byte(strings.Replace(goodHTML, "./assets/app-ak3c9.js", v, 1))); err == nil {
			t.Errorf("accepted %s", v)
		}
	}
	for _, v := range []string{goodHTML + goodHTML, goodHTML + "<script>alert()</script>", strings.Replace(goodHTML, "</script>", "text</script>", 1), "<iframe>"} {
		if _, _, err := references([]byte(v)); err == nil {
			t.Error("accepted invalid HTML")
		}
	}
	dir := makePage(t)
	put(t, dir, "dist/index.html", strings.Repeat(" ", maxHTML+1)+goodHTML)
	if _, err := discover(dir); err == nil {
		t.Fatal("oversize index")
	}
	put(t, dir, ManifestFile, strings.Repeat(" ", maxManifest+1)+goodManifest)
	if _, err := discover(dir); err == nil {
		t.Fatal("oversize manifest")
	}
}

func TestDiscoverRejectsLinks(t *testing.T) {
	for _, name := range []string{ManifestFile, "dist", "dist/assets", "dist/assets/app-ak3c9.js"} {
		dir := makePage(t)
		path := filepath.Join(dir, name)
		if err := os.Rename(path, path+"-target"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Base(path)+"-target", path); err != nil {
			t.Fatal(err)
		}
		if _, err := discover(dir); err == nil || strings.Contains(err.Error(), dir) {
			t.Fatalf("link %s, %v", name, err)
		}
	}
}
