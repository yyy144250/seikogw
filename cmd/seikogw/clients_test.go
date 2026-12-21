package main

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestLauncher(t *testing.T) {
	d := &Desktop{srv: &http.Server{}, active: 1, token: "never-echo", address: "127.0.0.1:8080"}
	defer d.clearClients()
	if _, e := d.Connect("codex", "a';echo bad"); e == nil {
		t.Fatal("model")
	}
	cmd, e := d.Connect("codex", "gpt-5")
	if e != nil || strings.Contains(cmd, d.token) {
		t.Fatal(e)
	}
	p := d.launch["codex"].path
	if e = d.Disconnect("codex"); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("still present")
	}
}
