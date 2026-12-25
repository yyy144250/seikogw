package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"strconv"
	"testing"
)

func TestIncidentRange(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := sampleStream("first", 10)
	a.Generation = "truncated"
	b := sampleStream("second", 30)
	b.Generation = "truncated"
	if err := db.write([]insight.Event{a, b}); err != nil {
		t.Fatal(err)
	}
	var batch []insight.Event
	for i := range 1200 {
		e := sampleStream(strconv.Itoa(i), int64(100+i*10))
		e.Generation = "stop"
		batch = append(batch, e)
	}
	if err := db.write(batch); err != nil {
		t.Fatal(err)
	}
	r, err := db.Diagnose(Scope{Until: 20000, Kind: "输出被截断"})
	if err != nil || r.Total != 1 || r.Recurring != 1 || r.Count != 2 || r.Verified != 1 || r.Groups[0].First != 10 {
		t.Fatal(err, r)
	}
}

func TestIncidentStatusWithoutComparableEntry(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var rows []insight.Event
	for i, status := range []int{401, 502, 502} {
		e := sampleStream(strconv.Itoa(i), int64(10+i))
		e.LauncherRevision, e.Wire, e.Status, e.StreamEnd = "", nil, status, ""
		rows = append(rows, e)
	}
	if err := db.write(rows); err != nil {
		t.Fatal(err)
	}
	d, err := db.Diagnose(Scope{Until: 100})
	if err != nil || len(d.Groups) != 3 || d.Verified != 0 || d.Recurring != 0 {
		t.Fatal(err, d)
	}
	for i, g := range d.Groups {
		if g.Status != rows[2-i].Status || g.Count != 1 || g.State != "unknown" {
			t.Errorf("group %d: %+v", i, g)
		}
	}
}
