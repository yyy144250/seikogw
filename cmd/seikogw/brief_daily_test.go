package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/brief"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestDailyPreview(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "daily.db"))
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	now := time.Now()
	e := insight.Event{ID: "private-id", Session: "private-session", At: now.UnixMilli(), Status: 502, Model: "private-model", Purpose: "private-purpose", Failure: "private-error", Known: true, Input: 800, Priced: true, Cost: 12.345}
	j.Record(e)
	j.Close()
	d := new(Desktop)
	key := insight.SessionKey(&e)
	if err = d.RenameSession(key, "private-label"); err != nil {
		t.Fatal(err)
	}
	source := brief.Source{Kind: "daily", From: store.Today(now).From, Until: now.UnixMilli() + 1, Snapshot: 1}
	for _, opts := range []brief.Options{{}, {Samples: true}, {Amounts: true}, {Amounts: true, Samples: true, Exclude: []string{e.ID}}} {
		p, err := d.AnalysisPreview(source, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range []string{p.Text, p.JSON} {
			if strings.Contains(text, key) || strings.Contains(text, "private") || !strings.Contains(text, "失败或受限") || !strings.Contains(text, "会话 1") || strings.Contains(text, "12.345") != opts.Amounts || strings.Contains(text, "USD") != opts.Amounts || strings.Contains(text, "HTTP 502") != (opts.Samples && len(opts.Exclude) == 0) {
				t.Fatal(opts, text)
			}
		}
	}
	source.From++
	if _, err = d.AnalysisPreview(source, brief.Options{}); err == nil {
		t.Fatal("bad day accepted")
	}
}
