package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestCostWatchReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cut := time.UnixMilli(100)
	e := pairEvent("before", 20, 2000, 0)
	key := insight.SessionKey(&e)
	if r, err := db.StartCostCheck(key, cut); err != nil || r.State != "unavailable" {
		t.Fatal(r, err)
	}
	if r, err := db.CostCheck(key); err != nil || r != nil {
		t.Fatal(r, err)
	}
	if err = db.write([]insight.Event{e}); err != nil {
		t.Fatal(err)
	}
	a, err := db.StartCostCheck(key, cut)
	if err != nil || a.State != "waiting" || a.CutAt != 100 || a.Snapshot != 1 {
		t.Fatal(a, err)
	}
	if _, err = db.StartCostCheck(key, cut.Add(time.Second)); !errors.Is(err, errCostWatchChanged) {
		t.Fatal("replaced baseline", err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.write([]insight.Event{pairEvent("follow", 130, 1700, 0)}); err != nil {
		t.Fatal(err)
	}
	b, err := db.CostCheck(key)
	if err != nil || b == nil || b.State != "ready" || b.Snapshot != a.Snapshot || b.CutAt != a.CutAt || b.Latest != 2 || b.After.IDs[0] != "follow" {
		t.Fatal(b, err)
	}
	if err = db.ClearCostCheck(key, a.CutAt); err != nil {
		t.Fatal(err)
	}
	if _, err = db.StartCostCheck(key, time.UnixMilli(180)); err != nil {
		t.Fatal(err)
	}
	if err = db.ClearCostCheck(key, a.CutAt); !errors.Is(err, errCostWatchChanged) {
		t.Fatal("stale deletion", err)
	}
	if live, err := db.CostCheck(key); err != nil || live == nil || live.State != "waiting" || live.Snapshot != 2 {
		t.Fatal(live, err)
	}
	if err = db.ClearCostCheck(key, 180); err != nil {
		t.Fatal(err)
	}
	if v, err := db.CostCheck(key); err != nil || v != nil {
		t.Fatal(v, err)
	}
	if n, err := db.ActivitySnapshot(); err != nil || n != 2 {
		t.Fatal("journal modified", n, err)
	}
}

func TestCostWatchConcurrentStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race.db")
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	e := pairEvent("one", 20, 2000, 0)
	key := insight.SessionKey(&e)
	if err = a.write([]insight.Event{e}); err != nil {
		t.Fatal(err)
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	done := make(chan error, 2)
	for _, db := range []*Store{a, b} {
		go func() { _, err := db.StartCostCheck(key, time.UnixMilli(80)); done <- err }()
	}
	first, second := <-done, <-done
	if !(first == nil && errors.Is(second, errCostWatchChanged) || second == nil && errors.Is(first, errCostWatchChanged)) {
		t.Fatal(first, second)
	}
}
