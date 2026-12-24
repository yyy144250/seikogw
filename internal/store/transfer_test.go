package store

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransfer(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p := AccountConfig{"team", "https://example.org", []string{"memo"}}
	if db.ImportConfigs([]AccountConfig{p, p}) == nil {
		t.Fatal("duplicate accepted")
	}
	if e = db.ImportConfigs([]AccountConfig{p}); e != nil {
		t.Fatal(e)
	}
	a, e := db.Catalog(t.Context())
	if e != nil || len(a) != 1 || a[0].Enabled || a[0].Keys[0].Source != "pending" {
		t.Fatal(e)
	}
	if e = db.SaveLocalKey(a[0].ID, a[0].Keys[0].ID, "memo", "fake-secret"); e != nil {
		t.Fatal(e)
	}
	b, e := db.AccountConfigs()
	data, _ := json.Marshal(b)
	if e != nil || strings.Contains(string(data), "fake-secret") || !strings.Contains(string(data), "memo") {
		t.Fatal("export")
	}
}

func TestPreviewConfigs(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p := AccountConfig{"test", "https://example.org", []string{"m"}}
	if db.PreviewConfigs([]AccountConfig{p, p}) == nil || db.PreviewConfigs([]AccountConfig{{p.Name, p.URL, []string{"m", "m"}}}) == nil {
		t.Fatal("duplicate")
	}
	if db.PreviewConfigs([]AccountConfig{p}) != nil || db.ImportConfigs([]AccountConfig{p}) != nil || db.PreviewConfigs([]AccountConfig{p}) == nil {
		t.Fatal("preview must not insert and must detect existing names")
	}
}
