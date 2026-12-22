package main

import (
	"net/http"
	"testing"
)

func TestPlanIsolation(t *testing.T) {
	d := Desktop{srv: &http.Server{}, active: 1, planID: "profile", route: planRoute, model: "fixed"}
	if e := d.refresh(0); e != nil || d.active != 1 {
		t.Fatal("API edits changed plan", e)
	}
	if _, e := d.Connect("claude", "fixed"); e == nil {
		t.Fatal("accepted Messages")
	}
	if _, e := d.Connect("codex", "other"); e == nil {
		t.Fatal("accepted another model")
	}
	if !d.supportsLauncher("codex") || d.supportsLauncher("unknown") {
		t.Fatal("launcher registry")
	}
	d.clear()
	if !d.supportsLauncher("claude") {
		t.Fatal("stale contract")
	}
	if d.planID != "" {
		t.Fatal("profile retained")
	}
}
