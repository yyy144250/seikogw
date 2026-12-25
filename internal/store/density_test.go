package store

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestDensityAcrossUsagePages(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "density.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	base := insight.Event{Status: 200, StreamEnd: insight.Completed, Audit: &insight.Audit{}, Known: true, Provider: 1, AccountRef: "a", SourceKind: "api", Purpose: "ordinary", Client: "codex", Path: "responses", Protocol: "chat", Upstream: "m", Input: 1200, Adapted: &insight.Shape{Total: 5000}}
	var rows []insight.Event
	for i := range 8 {
		e := base
		e.At = int64(i + 1)
		e.ID = fmt.Sprint(i)
		rows = append(rows, e)
	}
	for i := range 1005 {
		rows = append(rows, insight.Event{At: 10, ID: fmt.Sprint("other", i)})
	}
	target := base
	target.ID = "target"
	target.At = 100
	target.Input = 3000
	rows = append(rows, target)
	for i := range 25 {
		e := target
		e.At += int64(i)
		e.ID = fmt.Sprint("future", i)
		rows = append(rows, e)
	}
	if err = db.write(rows); err != nil {
		t.Fatal(err)
	}
	first, err := db.Usage(1, 200, 0, 0)
	alert := first.Density[target.ID]
	if err != nil || alert.Samples != 8 || alert.Ratio != 2.5 {
		t.Fatal(first.Density, err)
	}
	if next, err := db.Usage(1, 200, first.Snapshot, 1000); err != nil || len(next.Density) > 0 {
		t.Fatal(next.Density, err)
	}
	for i := range 20 {
		e := target
		e.At = 90
		e.ID = fmt.Sprint("late", i)
		if err = db.write([]insight.Event{e}); err != nil {
			t.Fatal(err)
		}
	}
	if back, err := db.Usage(1, 200, first.Snapshot, 25); err != nil || back.Density[target.ID] != alert {
		t.Fatal(back.Density, err)
	}
	if shorter, err := db.Usage(2, 200, first.Snapshot, 0); err != nil || shorter.Density[target.ID].Samples != 0 {
		t.Fatal(shorter.Density, err)
	}
	if fresh, err := db.Usage(1, 200, 0, 0); err != nil || fresh.Density[target.ID].Samples != 0 {
		t.Fatal(fresh.Density, err)
	}
}
