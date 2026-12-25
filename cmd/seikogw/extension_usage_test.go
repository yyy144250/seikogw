package main

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/insight"
)

func TestExtensionUsage(t *testing.T) {
	t.Setenv("SEIKOGW_DB_PATH", filepath.Join(t.TempDir(), "local.db"))
	ctx := context.Background()
	x, err := extensionUsage(ctx, "today")
	if err != nil || x.Input != nil || x.Cached != nil || x.CostUSD != nil || x.Requests != 0 {
		t.Fatal(x, err)
	}
	db, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	now := time.Now()
	e := insight.Event{ID: "private-request", Client: "private-launcher", Model: "private-model", Path: "/v1/responses", Status: 200, At: now.UnixMilli(), Known: true, Input: 60, Cached: 12, CacheReported: true, Priced: true, Cost: .08}
	j.Record(e)
	e.ID = "private-excluded"
	e.RelayOnly = true
	j.Record(e)
	e.ID = "private-before"
	e.RelayOnly = false
	e.At = now.AddDate(0, 0, -5).UnixMilli()
	j.Record(e)
	j.Record(insight.Event{ID: "private-unknown", At: now.UnixMilli(), Status: 502, Path: "/v1/responses"})
	j.Close()
	db.Close()
	for _, p := range []string{"today", "7d", "30d"} {
		x, err = extensionUsage(ctx, p)
		expected := 2
		if p == "today" {
			expected = 1
		}
		if err != nil || x.Success != expected || x.Requests != expected+1 || x.Failed != 1 || x.Known != expected || *x.Input != int64(expected)*60 || *x.Output != 0 || *x.Cached != 12*int64(expected) || *x.CostUSD != .08*float64(expected) {
			t.Fatal(x, err)
		}
		b, _ := json.Marshal(x)
		if strings.Contains(string(b), "private") {
			t.Fatal("raw data in summary")
		}
	}
	if _, err := extensionUsage(ctx, "custom"); err == nil {
		t.Fatal("bad scope")
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := extensionUsage(stop, "today"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
