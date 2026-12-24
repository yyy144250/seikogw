package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/store"
)

func TestProjectLaunch(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"object":"response","status":"completed","output":[]}`)
	}))
	defer upstream.Close()
	d, _, model := buddyFixture(t, upstream.URL)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(d.StartUnified(freeCatalogPort(t)))
	defer d.Stop()
	_, err := d.Connect("codex", model)
	check(err)
	shared := d.launch["codex"]
	open := func() error { return d.OpenProjectClient("codex", shared.Revision) }
	d.chooseWork = func() (string, error) { return "", nil }
	check(open())
	dir := t.TempDir()
	d.chooseWork = func() (string, error) { return dir, nil }
	if d.Project("launcher:"+shared.Revision, false) == nil || d.OpenProjectClient("codex", "stale") == nil {
		t.Fatal("untrusted binding")
	}
	var script string
	d.openTerminal = func(root, path string) error { script = path; return errors.New("failed to start") }
	if open() == nil || script == "" || len(d.launchKeys) != 1 || len(d.projectLaunches) != 0 {
		t.Fatal("launch failure")
	}
	for _, p := range []string{script, script + ".key"} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatal("temporary launch files retained")
		}
	}
	db, err := openStore()
	check(err)
	failed := strings.TrimPrefix(filepath.Base(script), "project-")
	if label, err := db.LinkedProject("launcher:" + failed); err != nil || label != "" {
		t.Fatal(label, err)
	}
	db.Close()

	d.openTerminal = func(root, path string) error {
		script = path
		body, err := os.ReadFile(path)
		check(err)
		if root != dir || strings.Contains(string(body), shared.access) || !strings.Contains(string(body), quote(path+".key")) || strings.Contains(string(body), dir) {
			t.Fatal("script not dedicated")
		}
		return nil
	}
	check(open())
	dir = t.TempDir()
	check(open())
	if len(d.projectLaunches) != 2 || len(d.launchKeys) != 3 || d.launch["codex"].Revision != shared.Revision {
		t.Fatal("grant reuse")
	}
	for _, l := range []launcher{d.projectLaunches[0], shared, d.projectLaunches[1]} {
		key, err := os.ReadFile(l.access)
		check(err)
		req, err := http.NewRequest("POST", "http://"+d.address+"/v1/responses", strings.NewReader(fmt.Sprintf(`{"model":%q,"input":"test"}`, model)))
		check(err)
		req.Header.Set("Authorization", "Bearer "+string(key))
		req.Header.Set("X-Launcher-Revision", d.projectLaunches[0].Revision)
		res, err := http.DefaultClient.Do(req)
		check(err)
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(res.StatusCode)
		}
	}
	view, err := d.State()
	check(err)
	if view.LatestProject == nil || view.LatestProject.Entry.Latest == nil || view.LatestProject.Entry.Command != "" || view.LatestProject.Project == "" {
		t.Fatal("missing project observation")
	}
	keys := d.launchKeys
	d.Stop()
	for _, k := range keys {
		if _, ok := d.clients.entries.Load(k); ok {
			t.Fatal("grant retained")
		}
	}
	if _, err := os.Stat(filepath.Dir(script)); !os.IsNotExist(err) {
		t.Fatal("temporary project files retained")
	}
	page, err := d.Activity(store.ActivityQuery{})
	check(err)
	ids := map[string]bool{}
	for _, r := range page.Rows {
		if r.LauncherRevision == shared.Revision {
			if r.Project != "" || r.ProjectID != "" {
				t.Fatal("shared launcher attributed")
			}
		} else {
			if r.ProjectSource != "launcher" || r.ProjectID == "" {
				t.Fatal("missing project")
			}
			ids[r.ProjectID] = true
		}
	}
	if page.Count != 3 || len(ids) != 2 {
		t.Fatal("same-named projects were merged")
	}
	check(d.Project("launcher:"+view.LatestProject.Entry.Revision, true))
	unassigned, err := d.Activity(store.ActivityQuery{Unassigned: true})
	check(err)
	if unassigned.Count != 2 {
		t.Fatal("wrong unlink scope")
	}
}
