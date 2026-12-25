package store

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

// Health, incident and detail entry points should lead to the same call.
// The later-account check intentionally uses observations after the snapshot.
func TestDiagnosticCardAccountChange(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "diagnostic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const day = 86400000
	prior := qualityEvent("reference", day)
	failed := qualityEvent("auth", day+100)
	failed.Status = 401
	failed.Wire.Attempts[0].Status = 401
	failed.StreamEnd = insight.Uncertain
	failed.Audit = &insight.Audit{Invalid: true}
	if err = db.write([]insight.Event{prior, failed}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.SaveBaseline(0, "reference", prior.ID); err != nil {
		t.Fatal(err)
	}
	health, err := db.ProviderHealth(1, time.UnixMilli(2*day))
	if err != nil || len(health.Lines) != 1 {
		t.Fatal(health, err)
	}
	id := health.Lines[0].Current.Diagnostic
	if id != failed.ID || health.Lines[0].Accounts[0].Current.Diagnostic != id {
		t.Fatal("wrong health sample", id)
	}
	diag, err := db.Diagnose(Scope{From: day, Until: 2 * day})
	if err != nil || len(diag.Groups) != 1 || diag.Groups[0].Samples[0] != id || diag.Groups[0].Kind != "授权失败" {
		t.Fatal(diag, err)
	}
	other := qualityEvent("alternate", day+200)
	other.AccountRef = "b"
	if err = db.write([]insight.Event{other}); err != nil {
		t.Fatal(err)
	}
	row, err := db.Activity(ActivityQuery{ID: id, Snapshot: health.Snapshot})
	if err != nil || len(row.Rows) != 1 || row.Rows[0].Outcome != "failure" || !row.Rows[0].Audit.Invalid {
		t.Fatal(row, err)
	}
	baselines, err := db.Baselines()
	if err != nil || len(baselines) != 1 {
		t.Fatal(baselines, err)
	}
	diff, err := db.CompareBaseline(baselines[0].ID, prior.ID, id)
	if err != nil || diff.Difference.Changes == 0 {
		t.Fatal(diff, err)
	}
	f, err := db.FollowUp(id)
	if err != nil || f.State != "changed" || f.Later == nil || f.Later.ID != other.ID || !strings.Contains(f.Reason, "原账号尚未验证") {
		t.Fatal(f, err)
	}
}
