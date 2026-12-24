package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestPortfolioDrill(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"one", "two"} {
		p, err := db.ProjectIdentity("same", name)
		if err != nil {
			t.Fatal(err)
		}
		e := sampleStream(name, 1)
		e.LauncherRevision = uuid.NewString()
		if err = db.LinkProject("launcher:"+e.LauncherRevision, p, ""); err != nil {
			t.Fatal(err)
		}
		if err = db.write([]insight.Event{e}); err != nil {
			t.Fatal(err)
		}
	}
	e := sampleStream("unbound", 2)
	peer := sampleStream("peer", 3)
	peer.RelayOnly = true
	if err = db.write([]insight.Event{e, peer}); err != nil {
		t.Fatal(err)
	}
	r, err := db.Portfolio(Scope{Until: 10})
	if err != nil || len(r.Projects) != 3 || r.Summary.Requests != 3 {
		t.Fatal(err, r)
	}
	for _, p := range r.Projects {
		a, err := db.Activity(ActivityQuery{Outlet: true, Unassigned: p.Key == "-", ProjectID: strings.TrimPrefix(p.Key, "-"), Target: "m", Until: 10})
		if err != nil || a.Count != 1 || a.Rows[0].ID != p.Latest {
			t.Fatal(err, p, a)
		}
	}
}
