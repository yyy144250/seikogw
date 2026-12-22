package main

import (
	"github.com/yyy144250/seikogw/internal/localfile"
	"os"
	"strings"
	"testing"
)

func TestCatalogUpgrade(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	_, path, _ := readIndex()
	if e := localfile.Replace(path, []byte(`{"Names":{"api/1/2":["private-model"]},"Hidden":{"api/1/2/x":true}}`)); e != nil {
		t.Fatal(e)
	}
	v, e := d.BackupCatalog()
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(v.Path)
	if e != nil || strings.Contains(string(raw), "private-model") {
		t.Fatal(e)
	}
	stamp := strings.TrimSuffix(strings.TrimPrefix(v.Path, path+"."), ".backup.json")
	if e = d.SetVisible("api/1/2/x", true); e != nil {
		t.Fatal(e)
	}
	if _, e = d.RestoreCatalog(stamp, "wrong"); e == nil {
		t.Fatal("stale")
	}
	before, _, _ := readIndex()
	if len(before.Hidden) > 0 {
		t.Fatal("changed")
	}
	if _, e = d.RestoreCatalog(stamp, v.Revision); e != nil {
		t.Fatal(e)
	}
	i, _, _ := readIndex()
	if !i.Hidden["api/1/2/x"] || len(i.Names) != 1 {
		t.Fatal(i)
	}
}
