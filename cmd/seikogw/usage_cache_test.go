package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/peer"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestUsageResume(t *testing.T) {
	tempDB(t)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const day = "2026-12-23"
	var reads, conditional atomic.Int64
	exit := uuid.NewString()
	host, e := peer.Listen("127.0.0.1:0", func(g peer.Grant, w http.ResponseWriter, r *http.Request) {
		s := deviceusage.Snapshot{Version: 1, Revision: reads.Add(1), Day: day, Exit: exit, Buckets: []deviceusage.Bucket{{Origin: exit, Totals: deviceusage.Totals{Requests: 7}}}}
		if dayTag(s) == r.URL.Query().Get("known") {
			conditional.Add(1)
		}
		raw, _ := json.Marshal(s)
		writeDay(w, r, string(raw))
	})
	must(e)
	defer host.Close()
	d := new(Desktop)
	for range 2 {
		raw, e := host.Invite(peer.Scope{Usage: true})
		must(e)
		must(d.PairUsage(raw))
	}
	ids := host.Grants()
	for _, g := range ids {
		must(d.RememberDevice(g.ID, true))
	}
	for range 2 {
		v, e := d.SyncUsage(day)
		must(e)
		if v.Report.Total.Requests != 7 {
			t.Fatal(v)
		}
		d = new(Desktop)
		must(d.restoreLinks())
	}
	if conditional.Load() != 2 {
		t.Fatal("full snapshot resent")
	}
	host.Close()
	v, e := d.SyncUsage(day)
	must(e)
	if v.Report.Total.Requests != 7 || v.Sources[ids[0].ID].Problem == "" {
		t.Fatal(v)
	}
	must(d.ForgetDevice(ids[0].ID))
	must(d.RememberDevice(ids[1].ID, false))
	d = new(Desktop)
	must(d.restoreLinks())
	v, e = d.SyncUsage(day)
	must(e)
	if v.Report.Total.Requests != 0 || len(d.devices.cache) > 0 {
		t.Fatal("stale cache")
	}
}

func TestTodayWhenPanelClosed(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	var count atomic.Int64
	exit := uuid.NewString()
	h, e := peer.Listen("127.0.0.1:0", func(g peer.Grant, w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		json.NewEncoder(w).Encode(deviceusage.Snapshot{Exit: exit, Day: r.URL.Query().Get("day"), Version: 1, Revision: 1, Buckets: []deviceusage.Bucket{}})
	})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	raw, _ := h.Invite(peer.Scope{Usage: true})
	if e = d.PairUsage(raw); e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	d.syncToday(now)
	d.syncToday(now)
	if count.Load() != 1 {
		t.Fatal("unexpected refresh count", count.Load())
	}
}
