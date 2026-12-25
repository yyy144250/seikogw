package store

import (
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestPinnedBaseline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "calls.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ok, other := sampleStream("one", 100), sampleStream("two", 120)
	bad := sampleStream("bad", 130)
	bad.StreamEnd = insight.MissingEnd
	legacy := sampleStream("legacy", 140)
	legacy.StreamRequested = nil
	if err := s.write([]insight.Event{ok, other, bad, legacy}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"bad", "legacy", "missing"} {
		if _, err := s.SaveBaseline(0, "name", id); err == nil {
			t.Fatalf("accepted %s", id)
		}
	}
	id, err := s.SaveBaseline(0, "first", ok.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveBaseline(0, "first", other.ID); err == nil {
		t.Fatal("silent replacement")
	}
	if _, err = s.SaveBaseline(id, "/private/path", other.ID); err == nil {
		t.Fatal("path accepted")
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.Baselines()
	if err != nil || len(rows) != 1 || rows[0].Request != ok.ID || rows[0].ID != id {
		t.Fatalf("%v %v", rows, err)
	}
	if got, err := s.SaveBaseline(id, "second", other.ID); err != nil || got != id {
		t.Fatal(got, err)
	}
	if _, err = s.db.Exec("DELETE FROM calls WHERE id=?", other.ID); err != nil {
		t.Fatal(err)
	}
	rows, err = s.Baselines()
	if err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	id, err = s.SaveBaseline(0, "first", ok.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteBaseline(id); err != nil {
		t.Fatal(err)
	}
	if page, err := s.Activity(ActivityQuery{ID: ok.ID}); err != nil || len(page.Rows) != 1 {
		t.Fatal("deleting pin lost request", err)
	}
}
