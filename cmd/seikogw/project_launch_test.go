package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	repository := func() string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "same")
		check(os.Mkdir(path, 0700))
		for _, args := range [][]string{{"init", "-q"}, {"commit", "--allow-empty", "-qm", "fixture"}} {
			cmd := exec.Command("git", append([]string{"-C", path, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)...)
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
			check(cmd.Run())
		}
		return path
	}
	dir := repository()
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
	dir = repository()
	check(open())
	if len(d.projectLaunches) != 2 || len(d.launchKeys) != 3 || d.launch["codex"].Revision != shared.Revision {
		t.Fatal("grant reuse")
	}
	for i, l := range []launcher{d.projectLaunches[0], shared, d.projectLaunches[1], d.projectLaunches[1]} {
		effort := "medium"
		if i == 3 {
			effort = "high"
		}
		key, err := os.ReadFile(l.access)
		check(err)
		req, err := http.NewRequest("POST", "http://"+d.address+"/v1/responses", strings.NewReader(fmt.Sprintf(`{"model":%q,"input":"test","reasoning":{"effort":%q}}`, model, effort)))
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
			if r.ProjectSource != "launcher" || r.ProjectID == "" || r.Revision == "" || !strings.HasPrefix(r.Project, "same / ") {
				t.Fatal("missing project")
			}
			ids[r.ProjectID] = true
		}
	}
	if page.Count != 4 || len(ids) != 2 {
		t.Fatal("same-named projects were merged")
	}
	q := store.Scope{From: time.Now().Add(-time.Hour).UnixMilli(), Until: time.Now().UnixMilli() + 1}
	p, err := d.Portfolio(q)
	check(err)
	if len(p.Projects) != 3 || p.Summary.Requests != 4 {
		t.Fatal(p)
	}
	for _, row := range p.Projects {
		if row.Requests != 2 {
			continue
		}
		q.Project = row.Key
	}
	if !ids[q.Project] {
		t.Fatal("missing repeated project")
	}
	v, err := d.Variants(q, "", "")
	check(err)
	if v.Total != 2 || len(v.Options) != 2 || v.Options[0].Inbound == v.Options[1].Inbound || len(v.Notes) == 0 {
		t.Fatal(v)
	}
	check(d.Project("launcher:"+view.LatestProject.Entry.Revision, true))
	unassigned, err := d.Activity(store.ActivityQuery{Unassigned: true})
	check(err)
	// The two calls on the last launcher join the one shared call.
	if unassigned.Count != 3 {
		t.Fatal("wrong unlink scope")
	}
}
