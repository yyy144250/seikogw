package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestCostWatches(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "history"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if rows, err := db.CostWatches(); err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	a, b := pairEvent("first", 10, 100, 0), pairEvent("last", 40, 300, 0)
	b.Session = "second"
	if err = db.write([]insight.Event{a, b}); err != nil {
		t.Fatal(err)
	}
	x, y := insight.SessionKey(&a), insight.SessionKey(&b)
	for i, k := range []string{x, y} {
		if _, err := db.StartCostCheck(k, time.UnixMilli(100+int64(i)*86400000)); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.RenameSession(x, "短日志"); err != nil {
		t.Fatal(err)
	}
	if rows, err := db.CostWatches(); err != nil || len(rows) != 2 || rows[0].Key != y || rows[1].Name != "短日志" || rows[1].CutAt != 100 {
		t.Fatal(rows, err)
	}
	if err = db.ClearCostCheck(x, 100); err != nil {
		t.Fatal(err)
	}
	if rows, err := db.CostWatches(); err != nil || len(rows) != 1 || rows[0].Key != y {
		t.Fatal(rows, err)
	}
}
