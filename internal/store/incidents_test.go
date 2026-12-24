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
