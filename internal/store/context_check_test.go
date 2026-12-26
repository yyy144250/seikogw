package store

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func contextCheckEvent(id string, at int64) insight.Event {
	e := pairEvent(id, at, 1200, 200)
	e.Inbound = insight.Measure([]byte(`{"input":"hello","tools":[]}`))
	return e
}

func openCheckStore(t *testing.T, path string) *Store {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestContextCheckTargets(t *testing.T) {
	db, key := recheckStore(t, contextCheckEvent("before", 10))
	cut := time.UnixMilli(100)
	for _, target := range []string{"", "TOTAL", "other", " tools", "tools\x00secret", "tools'); DROP TABLE calls; --"} {
		if _, err := db.StartContextCheck(key, target, cut); err == nil {
			t.Fatal("accepted invalid target", target)
		}
	}
	if saved, err := db.CostCheck(key); err != nil || saved != nil {
		t.Fatal(saved, err)
	}
	for _, target := range []string{"results", "messages", "tools", "instructions", "total"} {
		mark, err := db.StartContextCheck(key, target, cut)
		if err != nil || mark.State != "waiting" || mark.Target != target {
			t.Fatal(mark, err)
		}
		if saved, err := db.CostCheck(key); err != nil || saved == nil || saved.Target != target {
			t.Fatal(saved, err)
		}
		if err := db.ClearCostCheck(key, mark.CutAt); err != nil {
			t.Fatal(err)
		}
	}
}

func TestContextCheckLegacyEvidence(t *testing.T) {
	db, key := recheckStore(t, pairEvent("legacy", 10, 100, 0))
	cut := time.UnixMilli(100)
	if mark, err := db.StartContextCheck(key, "results", cut); err != nil || mark.State != "unavailable" || !mark.Before.LegacyContext {
		t.Fatal(mark, err)
	}
	if mark, err := db.StartCostCheck(key, cut); err != nil || mark.State != "waiting" || mark.Target != "" {
		t.Fatal(mark, err)
	}
}

const oldWatchSchema = `CREATE TABLE cost_watches(sid TEXT PRIMARY KEY, snapshot INTEGER NOT NULL, cut_at INTEGER NOT NULL)`
const oldWatchInsert = `INSERT INTO cost_watches(sid,snapshot,cut_at) VALUES(?,1,100) ON CONFLICT(sid) DO NOTHING`

func TestContextCheckOldClient(t *testing.T) {
	db, key := recheckStore(t, contextCheckEvent("before", 10))
	if _, err := db.indexSessions(0); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(oldWatchSchema); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		// Recreate exactly the same key, snapshot and cut using old SQL.
		if _, err := db.db.Exec(oldWatchInsert, key); err != nil {
			t.Fatal(err)
		}
		if rows, err := db.CostWatches(); err != nil || len(rows) != 1 || rows[0].Target != "" {
			t.Fatal(rows, err)
		}
		if _, err := db.StartContextCheck(key, "messages", time.UnixMilli(120)); !errors.Is(err, errCostWatchChanged) {
			t.Fatal("overwrote old marker", err)
		}
		if saved, err := db.CostCheck(key); err != nil || saved == nil || saved.Target != "" || saved.CutAt != 100 || saved.Snapshot != 1 {
			t.Fatal(saved, err)
		}
		if err := db.ClearCostCheck(key, 100); err != nil {
			t.Fatal(err)
		}
		if mark, err := db.StartContextCheck(key, "tools", time.UnixMilli(100)); err != nil || mark.Target != "tools" {
			t.Fatal(mark, err)
		}
		if _, err := db.db.Exec("DELETE FROM cost_watches WHERE sid=? AND cut_at=?", key, 100); err != nil {
			t.Fatal(err)
		}
	}
}

func TestContextCheckAcrossProcesses(t *testing.T) {
	path := os.Getenv("SEIKOGW_TEST_CONTEXT_CHECK_DB")
	child := path != ""
	if !child {
		path = filepath.Join(t.TempDir(), "history.db")
	}
	db := openCheckStore(t, path)
	e := contextCheckEvent("before", 10)
	key := insight.SessionKey(&e)
	if child {
		if _, err := db.StartContextCheck(key, "total", time.UnixMilli(120)); !errors.Is(err, errCostWatchChanged) {
			t.Fatal("replaced parent marker", err)
		}
		if err := db.write([]insight.Event{contextCheckEvent("after", 140)}); err != nil {
			t.Fatal(err)
		}
		if v, err := db.CostCheck(key); err != nil || v == nil || v.State != "ready" || v.Target != "messages" || v.Before.Context == nil || v.After.Context == nil {
			t.Fatal(v, err)
		}
		return
	}
	if err := db.write([]insight.Event{e}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.StartContextCheck(key, "messages", time.UnixMilli(100)); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestContextCheckAcrossProcesses$")
	cmd.Env = append(os.Environ(), "SEIKOGW_TEST_CONTEXT_CHECK_DB="+path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if v, err := db.CostCheck(key); err != nil || v == nil || v.Target != "messages" || v.CutAt != 100 || v.After.Samples != 1 {
		t.Fatal(v, err)
	}
}

func TestContextCheckConcurrentUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	a, b := openCheckStore(t, path), openCheckStore(t, path)
	e := contextCheckEvent("before", 10)
	key := insight.SessionKey(&e)
	if err := a.write([]insight.Event{e}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(oldWatchSchema); err != nil {
		t.Fatal(err)
	}
	type attempt struct {
		mark CostCheck
		err  error
	}
	done := make(chan attempt, 2)
	start := func(db *Store, target string, cut int64) {
		mark, err := db.StartContextCheck(key, target, time.UnixMilli(cut))
		done <- attempt{mark, err}
	}
	go start(a, "messages", 100)
	go start(b, "tools", 200)
	winner, loser := <-done, <-done
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || !errors.Is(loser.err, errCostWatchChanged) {
		t.Fatal(winner.err, loser.err)
	}
	v, err := a.CostCheck(key)
	if err != nil || v == nil || v.Target != winner.mark.Target || v.CutAt != winner.mark.CutAt {
		t.Fatal(v, err)
	}
}
