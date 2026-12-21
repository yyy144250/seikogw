package store

import (
	"github.com/yyy144250/seikogw/internal/config"
	"testing"
)

func TestRouteGroupEdit(t *testing.T) {
	s := testStore(t)
	if e := s.AddProvider(t.Context(), config.Provider{Name: "demo", URL: "https://example.org"}); e != nil {
		t.Fatal(e)
	}
	r := Route{Provider: 1, Alias: "dev", Model: "first", Weight: 1}
	if e := s.SaveRoute(r); e != nil {
		t.Fatal(e)
	}
	r.Model = "second"
	r.Priority = 1
	if e := s.SaveRoute(r); e != nil {
		t.Fatal(e)
	}
	r.ID = 2
	r.Model = "first"
	if s.SaveRoute(r) == nil {
		t.Fatal("collision")
	}
	r.Model = "backup"
	if e := s.SaveRoute(r); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Routes()
	if e != nil || len(rows) != 2 || rows[1].Model != "backup" {
		t.Fatal(rows, e)
	}
}
