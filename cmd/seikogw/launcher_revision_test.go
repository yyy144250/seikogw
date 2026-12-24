package main

import (
	"encoding/json"
	"fmt"
	"github.com/yyy144250/seikogw/internal/store"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestLauncherRevision(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"object":"response","status":"completed","output":[]}`)
	}))
	defer u.Close()
	d, _, m := buddyFixture(t, u.URL)
	if err := d.StartUnified(freeCatalogPort(t)); err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	keys := map[string]string{}
	for i := 0; i < 3; i++ {
		if i == 2 {
			if err := d.Disconnect("codex"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := d.Connect("codex", m); err != nil {
			t.Fatal(err)
		}
		l := d.launch["codex"]
		k, err := os.ReadFile(l.access)
		if err != nil || l.Revision == "" || keys[l.Revision] != "" || l.Revision == string(k) {
			t.Fatal("revision")
		}
		keys[l.Revision] = string(k)
	}
	d.chooseWork = func() (string, error) { return "", nil }
	if err := d.OpenClient("codex"); err != nil {
		t.Fatal(err)
	}
	before, err := d.State()
	if err != nil || before.Clients["codex"].Opened || before.Clients["codex"].Latest != nil {
		t.Fatal("canceled picker", err)
	}
	keys[""] = d.AccessKey()
	var wg sync.WaitGroup
	for _, k := range keys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _ := http.NewRequest("POST", "http://"+d.address+"/v1/responses", strings.NewReader(fmt.Sprintf(`{"model":%q,"input":"test"}`, m)))
			r.Header.Set("Authorization", "Bearer "+k)
			r.Header.Set("X-Launcher-Revision", "fake")
			res, err := http.DefaultClient.Do(r)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			if res.StatusCode != 200 {
				t.Error(res.StatusCode)
			}
		}()
	}
	wg.Wait()
	after, err := d.State()
	current := after.Clients["codex"]
	if err != nil || current.Latest == nil || current.Latest.Model != m || current.Latest.Outcome != "success" {
		t.Fatal("missing latest", err)
	}
	d.Stop()
	p, err := d.Activity(store.ActivityQuery{})
	if err != nil || p.Count != 4 {
		t.Fatal(err, p.Count)
	}
	b, _ := json.Marshal(p)
	for _, e := range p.Rows {
		if e.LauncherRevision == current.Revision && e.ID != current.Latest.ID {
			t.Fatal("another grant supplied latest request")
		}
		k := keys[e.LauncherRevision]
		if k == "" || strings.Contains(string(b), k) {
			t.Fatal("missing, duplicate or leaked grant")
		}
		if _, ok := d.clients.entries.Load(k); ok {
			t.Fatal("grant retained on shutdown")
		}
		delete(keys, e.LauncherRevision)
		if e.LauncherRevision != "" && (e.ExpectedModel != m || e.Client != "codex") || e.LauncherRevision == "" && (e.ExpectedModel != "" || e.Client != "") {
			t.Fatal("wrong attribution")
		}
	}
}
