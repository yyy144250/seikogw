package main

import (
	"net/http"
	"os"
	"testing"
)

func TestOpenClientGuards(t *testing.T) {
	d := &Desktop{srv: &http.Server{}, active: 1, token: "test", address: "127.0.0.1:8080"}
	defer d.clearClients()
	d.chooseWork = func() (string, error) { return "", nil }
	if e := d.OpenClient("codex"); e != nil {
		t.Fatal(e)
	}
	d.chooseWork = func() (string, error) { return t.TempDir(), nil }
	if d.OpenClient("unknown") == nil {
		t.Fatal("unknown client")
	}
	if _, e := d.Connect("codex", "demo"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(d.launch["codex"].path, []byte("changed"), 0700); e != nil {
		t.Fatal(e)
	}
	if d.OpenClient("codex") == nil {
		t.Fatal("changed launcher")
	}
}
