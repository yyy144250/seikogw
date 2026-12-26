package store

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/requestshape"
)

const contextProjectID = "123456abcdef"

func contextFixture(t *testing.T, events []insight.Event) *Store {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "local"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.write(events); err != nil {
		t.Fatal(err)
	}
	// Bind individual requests as a historical session assignment would.
	if _, err := db.db.Exec("INSERT INTO project_links SELECT 'session:'||id,?,'' FROM calls", "same / "+contextProjectID); err != nil {
		t.Fatal(err)
	}
	return db
}

func contextCall(id, session string, at int64, size int) insight.Event {
	return insight.Event{ID: id, Session: session, At: at, DurationMS: 1,
		Inbound: &insight.Shape{Version: requestshape.Version, Total: size, Messages: size}}
}

func TestProjectContextParentAndCoverage(t *testing.T) {
	rows := []insight.Event{
		{ID: "root", Session: "secret-session", Response: "root", At: 1},
		{ID: "link", Parent: "root", Response: "link", At: 2},
		{ID: "one", Parent: "link", At: 10, Inbound: &insight.Shape{Total: 100, Other: 100}},
		{ID: "two", Parent: "link", At: 20, Inbound: &insight.Shape{Total: 20, Version: 99}},
		{ID: "three", Parent: "link", At: 30},
		{ID: "none", At: 30},
		{ID: "wrong", At: 31, Parent: "link", OriginDevice: "other"},
		{ID: "relay", At: 32, RelayOnly: true, Session: "relay"},
		{ID: "offline", At: 33, Path: "local"},
		{ID: "test", At: 34, Model: "demo/test/0/0/seiko-check"},
	}
	db := contextFixture(t, rows)
	snap := int64(len(rows))
	if err := db.write([]insight.Event{{ID: "duplicate", At: 100, Response: "root"}}); err != nil {
		t.Fatal(err)
	}
	now, err := db.projectContext(contextProjectID, 10, 40, snap+1)
	if err != nil || now.Sessions != 0 || now.MissingSession != 5 {
		t.Fatal(now, err)
	}
	old, err := db.projectContext(contextProjectID, 10, 40, snap)
	if err != nil || old.Sessions != 1 || old.PartialSessions != 1 || old.Requests != 3 || old.MissingSession != 2 || old.Measured != 1 || old.Legacy != 1 || old.Invalid != 1 || old.Advised != 0 {
		t.Fatal(old, err)
	}
	empty, err := db.projectContext(contextProjectID, 10, 40, 0)
	if err != nil || empty.Requests != 0 || empty.MissingSession != 0 {
		t.Fatal(empty, err)
	}
}

func TestProjectContextBoundaries(t *testing.T) {
	var rows []insight.Event
	for _, s := range []string{"cross", "unlinked", "before", "after", "gap", "valid"} {
		rows = append(rows, contextCall(s+"a", s, 10, 100), contextCall(s+"b", s, 30, 65536))
	}
	rows = append(rows,
		contextCall("other", "cross", 20, 100),
		contextCall("no-link", "unlinked", 20, 100),
		contextCall("prior", "before", 9, 65536),
		contextCall("next", "after", 31, 100),
		insight.Event{ID: "missing", Session: "gap", At: 20},
		contextCall("outside", "valid", 1, 65536),
	)
	rows[12].ProjectID = contextProjectID
	db := contextFixture(t, rows)
	if _, err := db.db.Exec(`UPDATE project_links SET project='same / 012345abcdef' WHERE task='session:other';
	DELETE FROM project_links WHERE task='session:no-link'`); err != nil {
		t.Fatal(err)
	}
	x, err := db.projectContext(contextProjectID, 10, 31, int64(len(rows)))
	if err != nil || x.Requests != 13 || x.Sessions != 6 || x.PartialSessions != 5 || x.Measured != 12 || x.Advised != 1 || x.Spike != 1 || len(x.Examples) != 1 {
		t.Fatal(x, err)
	}
	want := ProjectContextExample{RequestID: "validb", Kind: "spike", Target: "messages", State: requestshape.SpikeUncertain, At: 30, Bytes: 65436, Requests: 2, Partial: true}
	if x.Examples[0] != want {
		t.Fatal(x.Examples[0])
	}
}

func TestProjectContextAdvice(t *testing.T) {
	var rows []insight.Event
	for i := range 5 {
		call := contextCall(fmt.Sprint("carry", i), "secret-session", int64(10*i+1), 100)
		if i > 0 {
			call.Inbound = &insight.Shape{Version: requestshape.Version, Total: 65536, Results: 65536}
			call.Tools = []insight.Tool{{ID: "secret-id", Name: "secret-tool", Result: "secret-result", Bytes: 65536}}
		}
		rows = append(rows, call)
	}
	for i := range 7 {
		for j := range 3 {
			rows = append(rows, contextCall(fmt.Sprintf("r%d%d", i, j), fmt.Sprint(i), int64(j+10), 8192))
		}
	}
	db := contextFixture(t, rows)
	x, err := db.projectContext(contextProjectID, 0, 60, int64(len(rows)))
	if err != nil || x.Sessions != 8 || x.Requests != 26 || x.Advised != 8 || x.Carry != 1 || x.Spike != 1 || x.Recurring != 8 || len(x.Examples) != 5 {
		t.Fatal(x, err)
	}
	want := ProjectContextExample{RequestID: "carry4", Kind: "carry", Target: "results", At: 41, Bytes: 3 * 65536, Count: 3, Requests: 5}
	if x.Examples[0] != want || x.Examples[1].RequestID != "r02" || x.Examples[4].RequestID != "r32" || x.Examples[1].Count != 3 {
		t.Fatal(x.Examples)
	}
	if b, err := json.Marshal(x); err != nil || strings.Contains(string(b), "secret") {
		t.Fatal(string(b), err)
	}
}
