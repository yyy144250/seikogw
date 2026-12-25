package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestSessionProgressJourney(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "local.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	base := insight.Event{ID: "private-anchor", At: 1000, DurationMS: 20, Session: "private-thread", Client: "codex", Status: 502, Purpose: "ordinary", Model: "private-model"}
	j.Record(base)
	next := base
	next.Status, next.StreamEnd, next.Generation = 200, insight.Completed, insight.GenStop
	for i := range 40 {
		e := next
		e.ID = fmt.Sprintf("private-%d", i)
		e.At += int64(i+1) * 100000
		switch i {
		case 0:
			e.Session = "another"
		case 1:
			e.Purpose = "title"
		case 2:
			e.Generation = insight.GenTools
			e.Requested = insight.Requested(nil, []byte(`{"type":"response.output_item.done","item":{"type":"function_call","call_id":"private-id","name":"read"}}`))
		default:
			e.Tools = insight.Tools([]byte(`{"input":[{"type":"function_call_output","call_id":"private-id","output":"private-result"}]}`))
		}
		j.Record(e)
	}
	j.Close()
	d := new(Desktop)
	p, err := d.SessionProgress(base.ID, 0)
	if err != nil || p.Activity.Replies != 37 || p.Activity.Tools != 1 || p.Activity.Auxiliary != 1 {
		t.Fatal(p, err)
	}
	r, err := d.SessionReview(p.Session, p.Snapshot)
	if err != nil || r.Handoffs.Matched != 1 || len(r.Handoffs.Samples) != 1 {
		t.Fatal(r, err)
	}
	pair := r.Handoffs.Samples[0]
	for _, id := range []string{pair.Proposed, pair.Returned} {
		page, err := d.Activity(store.ActivityQuery{ID: id, Session: p.Session, Snapshot: p.Snapshot})
		if err != nil || page.Count != 1 || page.Rows[0].ID != id || page.Rows[0].Session != p.Session {
			t.Fatal(page, err)
		}
	}
	src := brief.Source{Kind: "request", ID: base.ID, Snapshot: p.Snapshot}
	for _, related := range []bool{false, true} {
		preview, err := d.AnalysisPreview(src, brief.Options{Related: related})
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range []string{preview.JSON, preview.Text} {
			if strings.Contains(v, "private-") || strings.Contains(v, "回复正常结束 37 次") != related || strings.Contains(v, "原线路核对") != related {
				t.Fatal(v)
			}
		}
	}
}
