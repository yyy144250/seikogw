package main

import (
	"github.com/yyy144250/seikogw/internal/localfile"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buddyFixture(t *testing.T, url string) (*Desktop, string, string) {
	t.Helper()
	tempDB(t)
	dir := t.TempDir()
	t.Setenv("WORKBUDDY_CONFIG_DIR", dir)
	t.Setenv("SEIKOGW_PROVIDER_WB", "fake")
	d := new(Desktop)
	t.Cleanup(d.Stop)
	if e := d.Add("demo", url); e != nil {
		t.Fatal(e)
	}
	if e := d.AddKey(1, "one", "SEIKOGW_PROVIDER_WB", true); e != nil {
		t.Fatal(e)
	}
	i, path, _ := readIndex()
	i.Names["api/1/1"] = []string{"demo", "other"}
	if e := localfile.Write(path, i); e != nil {
		t.Fatal(e)
	}
	return d, filepath.Join(dir, "models.json"), "api/1/1/demo"
}
func TestBuddyRestore(t *testing.T) {
	d, path, id := buddyFixture(t, "http://127.0.0.1:12345")
	port := freeCatalogPort(t)
	const original = `[ {"id":"user"} ]`
	apply := func(ids []string) {
		v, e := d.WorkBuddyState()
		if e != nil {
			t.Fatal(e)
		}
		if e = d.SetWorkBuddy(ids, port, v.Revision); e != nil {
			t.Fatal(e)
		}
	}
	apply([]string{id})
	apply(nil)
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("new file not removed")
	}
	if e := os.WriteFile(path, []byte(original), 0600); e != nil {
		t.Fatal(e)
	}
	apply([]string{id})
	apply(nil)
	if b, _ := os.ReadFile(path); string(b) != original {
		t.Fatal("original bytes not restored")
	}
	apply([]string{id})
	v, _ := d.WorkBuddyState()
	b, _ := os.ReadFile(path)
	if e := os.WriteFile(path, []byte(strings.Replace(string(b), "user", "external", 1)), 0600); e != nil {
		t.Fatal(e)
	}
	if d.SetWorkBuddy(nil, port, v.Revision) == nil || d.RestartWorkBuddy(v.Revision) == nil {
		t.Fatal("stale preview")
	}
	apply(nil)
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "external") || strings.Contains(string(b), "SeikoGW") {
		t.Fatal("merge failed")
	}
}

func TestWorkBuddyMulti(t *testing.T) {
	d, file, id := buddyFixture(t, "http://127.0.0.1:12345")
	port := freeCatalogPort(t)
	for _, ids := range [][]string{{id, "api/1/1/other"}, {"api/1/1/other", id}, {id}, nil} {
		v, e := d.WorkBuddyState()
		if e != nil {
			t.Fatal(e)
		}
		if e = d.SetWorkBuddy(ids, port, v.Revision); e != nil {
			t.Fatal(e)
		}
		if len(ids) == 0 {
			if _, err := os.Stat(file); !os.IsNotExist(err) {
				t.Fatal("catalog leaked")
			}
			continue
		}
		var rows []struct{ ID string }
		if err := localfile.Read(file, &rows); err != nil || len(rows) != len(ids) {
			t.Fatal(err)
		}
		for i, s := range ids {
			if rows[i].ID != s {
				t.Fatal("wrong model order")
			}
		}
	}
}

func TestCodeBuddyIsolation(t *testing.T) {
	d, wb, id := buddyFixture(t, "http://127.0.0.1:1234")
	dir := t.TempDir()
	t.Setenv("CODEBUDDY_CONFIG_DIR", dir)
	port := freeCatalogPort(t)
	v, _ := d.BuddyStatus(codeID)
	if e := d.SetBuddy(codeID, []string{id}, port, v.Revision); e != nil {
		t.Fatal(e)
	}
	var b struct{ Models []struct{ ID string } }
	if e := localfile.Read(v.Path, &b); e != nil || len(b.Models) != 1 || b.Models[0].ID != id {
		t.Fatal(e)
	}
	if _, e := os.Stat(wb); !os.IsNotExist(e) {
		t.Fatal("wrong target")
	}
	v, _ = d.BuddyStatus(codeID)
	if e := d.SetBuddy(codeID, nil, port, v.Revision); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(v.Path); !os.IsNotExist(e) {
		t.Fatal("not restored")
	}
	if _, e := d.BuddyStatus("../other"); e == nil {
		t.Fatal("unknown client")
	}
}

func TestBuddyCLI(t *testing.T) {
	d, _, id := buddyFixture(t, "http://127.0.0.1:1234")
	t.Setenv("CODEBUDDY_CONFIG_DIR", t.TempDir())
	v, _ := d.BuddyStatus(codeID)
	if e := d.SetBuddy(codeID, []string{id}, freeCatalogPort(t), v.Revision); e != nil {
		t.Fatal(e)
	}
	v, _ = d.BuddyStatus(codeID)
	if cmd, e := d.CodeBuddyCommand(id, v.Revision); e != nil || cmd != "codebuddy --model 'api/1/1/demo'" {
		t.Fatal(cmd, e)
	}
	if _, e := d.CodeBuddyCommand("bad", v.Revision); e == nil {
		t.Fatal("outside list")
	}
	if _, e := d.CodeBuddyCommand(id, "stale"); e == nil {
		t.Fatal("stale command")
	}
}

func TestBuddyDrift(t *testing.T) {
	d, file, id := buddyFixture(t, "http://127.0.0.1:1234")
	v, _ := d.WorkBuddyState()
	if e := d.SetWorkBuddy([]string{id}, freeCatalogPort(t), v.Revision); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(file, []byte("[]"), 0600); e != nil {
		t.Fatal(e)
	}
	v, _ = d.WorkBuddyState()
	if v.Warning == "" || d.RestartBuddy(buddyID, v.Revision) == nil {
		t.Fatal("stale config accepted")
	}
}
