package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestAnalysisPreview(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "brief.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	journal := db.Journal()
	const private = "fake-secret-prompt"
	e := insight.Event{ID: "one", Session: private, At: 1, Client: "codex", Attempts: 1, Protocol: "responses", Provider: 2, Upstream: private, Model: private, Status: 200, Known: true, Input: 800, Output: 200}
	journal.Record(e)
	e.ID = "late"
	e.Input = 123456
	journal.Record(e)
	journal.Close()
	db, err = openStore()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	list, err := db.Sessions(store.SessionQuery{Request: "one"})
	if err != nil || len(list.Rows) != 1 {
		t.Fatal(err, list)
	}
	d := new(Desktop)
	s := brief.Source{Kind: "session", ID: list.Rows[0].Key, Snapshot: 1}
	p, err := d.AnalysisPreview(s, brief.Options{Samples: true})
	if err != nil || len(p.Links) != 1 || strings.Contains(p.Text+p.JSON, private) || strings.Contains(p.Text, "123456") || !strings.Contains(p.Text, "800") {
		t.Fatal(err, p)
	}
	line := brief.Source{Kind: "quality", From: 0, Until: 86400000, Model: private, Provider: 2, Snapshot: 2}
	q, err := d.AnalysisPreview(line, brief.Options{})
	if err != nil || strings.Contains(q.Text+q.JSON, private) || !strings.Contains(q.Text, "本期") {
		t.Fatal(err, q)
	}
	s.Kind = "request"
	s.ID = "late"
	if _, err = d.AnalysisPreview(s, brief.Options{}); err == nil {
		t.Fatal("record beyond snapshot")
	}
	s.Snapshot = 0
	p, err = d.AnalysisPreview(s, brief.Options{})
	if err != nil || p.Links["E1"] != "late" {
		t.Fatal(err, p)
	}
}
