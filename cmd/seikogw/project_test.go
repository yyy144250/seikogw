package main

import (
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"testing"
)

func TestProject(t *testing.T) {
	tempDB(t)
	db, e := openStore()
	if e != nil {
		t.Fatal(e)
	}
	j := db.Journal()
	id := uuid.NewString()
	j.Record(insight.Event{ID: "a", Task: insight.Task{ID: id}})
	j.Close()
	d := Desktop{chooseRepo: func() (string, error) { return filepath.Abs("../..") }}
	if e = d.Project(id, false); e != nil {
		t.Fatal(e)
	}
	h, e := d.History()
	if e != nil || len(h) != 1 || h[0].Revision == "" {
		t.Fatal(h, e)
	}
	if e = d.Project(id, true); e != nil {
		t.Fatal(e)
	}
	h, _ = d.History()
	if h[0].Revision != "" {
		t.Fatal(h)
	}
}
