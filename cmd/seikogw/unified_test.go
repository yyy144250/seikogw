package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/routegroup"
)

func freeCatalogPort(t *testing.T) int {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
func TestUnified(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	defer d.Stop()
	for n := 1; n <= 2; n++ {
		label := fmt.Sprint(n)
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/models" {
				fmt.Fprint(w, `{"data":[{"id":"demo"}]}`)
				return
			}
			var b struct{ Model string }
			json.NewDecoder(r.Body).Decode(&b)
			if b.Model != "demo" || r.Header.Get("Authorization") != "Bearer secret"+label {
				t.Error("wrong upstream")
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[]}`)
		}))
		defer h.Close()
		t.Setenv("SEIKOGW_PROVIDER_TEST_"+label, "secret"+label)
		id := int64(n)
		for _, e := range []error{d.Add("demo"+label, h.URL), d.AddKey(id, "key", "SEIKOGW_PROVIDER_TEST_"+label, true), d.SyncSource(id, id, "")} {
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	if e := d.StartUnified(freeCatalogPort(t)); e != nil {
		t.Fatal(e)
	}
	if err := d.StartUnified(freeCatalogPort(t)); err == nil {
		t.Fatal("accepted a different port")
	}
	if _, err := d.Connect("codex", "missing"); err == nil {
		t.Fatal("accepted missing model")
	}
	group := routegroup.Group{Name: "both", AllowPaid: true, IDs: []string{"api/1/1/demo", "api/2/2/demo"}}
	if err := d.ChangeGroup(group, false); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Connect("codex", group.ID()); err != nil {
		t.Fatal(err)
	}
	if err := d.SetVisible(group.IDs[0], false); err == nil {
		t.Fatal("hid active group member")
	}
	if err := d.Disconnect("codex"); err != nil {
		t.Fatal(err)
	}
	if err := d.ChangeGroup(group, true); err != nil {
		t.Fatal(err)
	}
	send := func(id string, want int) {
		r, _ := http.NewRequest("POST", "http://"+d.address+"/v1/chat/completions", strings.NewReader(`{"model":"`+id+`","messages":[]}`))
		r.Header.Set("Authorization", "Bearer "+d.AccessKey())
		res, e := http.DefaultClient.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatal(id, res.StatusCode)
		}
	}
	send("api/1/1/demo", 200)
	send("api/2/2/demo", 200)
	send("demo", 503)
	if e := d.SetVisible("api/1/1/demo", false); e != nil {
		t.Fatal(e)
	}
	send("api/1/1/demo", 503)
	ms, e := d.Directory()
	if e != nil || len(ms) != 2 || !ms[0].Hidden {
		t.Fatal(ms, e)
	}
	if e := d.SetVisible("api/1/1/demo", true); e != nil {
		t.Fatal(e)
	}
	send("api/1/1/demo", 200)
	if e := d.Toggle(1, 1, false); e != nil {
		t.Fatal(e)
	}
	send("api/1/1/demo", 503)
	send("api/2/2/demo", 200)
}

func TestSyncFailureKeepsPublishedDirectory(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("unexpected discovery request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	d, _, id := buddyFixture(t, upstream.URL)
	if err := d.SetVisible(id, false); err != nil {
		t.Fatal(err)
	}
	if d.SyncSource(1, 1, "") == nil {
		t.Fatal("expected failed model discovery")
	}
	list, err := d.Directory()
	if err != nil || len(list) != 2 || list[0].ID != id || !list[0].Hidden {
		t.Fatal("cached models or visibility lost", err)
	}
}
