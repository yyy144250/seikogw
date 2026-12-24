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

func TestOldBackupPreservesPrice(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	_, path, _ := readIndex()
	if e := localfile.Replace(path, []byte(`{"Prices":{"api/1/2/x":{"Input":2,"Output":3}}}`)); e != nil {
		t.Fatal(e)
	}
	stamp := "1700000000000000000"
	file := path + "." + stamp + ".backup.json"
	write := func(raw string) {
		t.Helper()
		if e := localfile.Replace(file, []byte(raw)); e != nil {
			t.Fatal(e)
		}
	}
	write(`{"Version":1,"At":1700000000,"Hidden":{"api/1/2/x":true}}`)
	v, e := d.RestoreCatalog(stamp, "")
	if e != nil || !strings.Contains(v.Summary, "保留当前单价") {
		t.Fatal(v, e)
	}
	if _, e = d.RestoreCatalog(stamp, v.Revision); e != nil {
		t.Fatal(e)
	}
	i, _, e := readIndex()
	if e != nil || i.Prices["api/1/2/x"].Input != 2 || !i.Hidden["api/1/2/x"] {
		t.Fatal(i, e)
	}
	files, e := d.CatalogBackups()
	if e != nil || len(files) != 2 {
		t.Fatal(files, e)
	}
	write(`{"Version":1,"At":1700000000,"Hidden":{},"Prices":{"api/1/2/x":{"Input":-1,"Output":2}}}`)
	if _, e = d.RestoreCatalog(stamp, ""); e == nil {
		t.Fatal("accepted invalid prices")
	}
}
