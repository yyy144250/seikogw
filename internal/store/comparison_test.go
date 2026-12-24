package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"math"
	"path/filepath"
	"strconv"
	"testing"
)

func TestCompareUsage(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "usage"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var batch []insight.Event
	add := func(r insight.Event) { r.ID = strconv.Itoa(len(batch)); batch = append(batch, r) }
	for range 1000 {
		add(insight.Event{At: 1, Known: true, Priced: true, Cost: .1, Model: "a"})
	}
	for range 1200 {
		add(insight.Event{At: 86400000, Known: true, Priced: true, Cost: .15, Model: "a"})
	}
	add(insight.Event{At: 86400000, RelayOnly: true, Known: true, Priced: true, Cost: 99})
	add(insight.Event{At: 86400000, SourceKind: "subscription", Known: true, Priced: true, Cost: 99})
	add(insight.Event{At: 86400000})
	add(insight.Event{At: 172800000, Known: true, Priced: true, Cost: 99})
	if e = db.write(batch); e != nil {
		t.Fatal(e)
	}
	r, e := db.CompareUsage("1970-01-01", "1970-01-02", "model")
	if e != nil || r.After.Requests != 1202 || r.After.Known != 1201 || r.After.Subscription != 1 || r.After.Priced != 1200 || math.Abs(r.Volume-20) > 1e-7 || math.Abs(r.Average-60) > 1e-7 || math.Abs(r.Delta-80) > 1e-7 || r.Groups[0].Name != "a" {
		t.Fatal(e, r)
	}
}
