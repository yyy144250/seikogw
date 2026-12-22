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
	d.clear()
	if d.planID != "" {
		t.Fatal("profile retained")
	}
}
