package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/peer"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDesktopPair(t *testing.T) {
	tempDB(t)
	a, b := new(Desktop), new(Desktop)
	if a.Devices().Address != "" {
		t.Fatal("default on")
	}
	if e := a.StartSharing("127.0.0.1"); e != nil {
		t.Fatal(e)
	}
	defer a.StopSharing()
	raw, e := a.UsageInvitation()
	if e != nil {
		t.Fatal(e)
	}
	if e = b.PairUsage(raw); e != nil {
		t.Fatal(e)
	}
	ids := a.Devices().Granted
	if len(ids) != 1 || b.Devices().Sources[ids[0]] != a.Devices().Address {
		t.Fatal(ids)
	}
	id := ids[0]
	get := func(status int) {
		r, e := b.devices.links[id].Do(t.Context(), http.MethodGet, "/usage?day=2026-12-23", nil)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		if r.StatusCode != status {
			t.Fatal(r.StatusCode)
		}
		if status == 200 {
			var s deviceusage.Snapshot
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()
			if dec.Decode(&s) != nil || s.Day != "2026-12-23" || s.Exit == "" {
				t.Fatal(s)
			}
		}
	}
	get(200)
	a.RevokeDevice(id)
	get(401)
	b.ForgetDevice(id)
	a.StopSharing()
	if len(b.Devices().Sources) != 0 || a.Devices().Address != "" {
		t.Fatal("not cleared")
	}
}

func TestSyncUsage(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	const day = "2026-12-23"
	var revision atomic.Int64
	origin := uuid.NewString()
	exit := uuid.NewString()
	h, e := peer.Listen("127.0.0.1:0", func(g peer.Grant, w http.ResponseWriter, r *http.Request) {
		n := revision.Load()
		if n == 0 {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(deviceusage.Snapshot{Day: day, Version: 1, Revision: n, Exit: exit, Buckets: []deviceusage.Bucket{{Origin: origin, Totals: deviceusage.Totals{Requests: n}}}})
	})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	for range 2 {
		raw, _ := h.Invite(peer.Scope{Usage: true})
		if e = d.PairUsage(raw); e != nil {
			t.Fatal(e)
		}
	}
	check := func(date string, n, want int64, failed bool) {
		t.Helper()
		revision.Store(n)
		v, e := d.SyncUsage(date)
		if e != nil || v.Report.Origins[origin].Requests != want || v.Report.Exits[exit].Requests != want || v.Report.Total.Requests != want || len(v.Sources) != 2 || strings.Contains(v.Report.Export, exit) {
			t.Fatal(v, e)
		}
		for _, s := range v.Sources {
			if (s.Problem != "") != failed || (s.Updated > 0) != (want > 0) {
				t.Fatal(s)
			}
		}
	}
	check(day, 0, 0, true)
	check(day, 5, 5, false)
	check(day, 0, 5, true)
	check("2026-12-24", 0, 0, true)
	check(day, 2, 5, true)
	check(day, 9, 9, false)
	for id := range d.Devices().Sources {
		h.Revoke(id)
	}
	check(day, 10, 9, true)
	for id := range d.Devices().Sources {
		d.ForgetDevice(id)
	}
	v, e := d.SyncUsage(day)
	if e != nil || v.Report.Total.Requests != 0 || len(d.devices.cache) > 0 {
		t.Fatal(v, e)
	}
}

func TestDeviceName(t *testing.T) {
	tempDB(t)
	a, b := new(Desktop), new(Desktop)
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(a.StartSharing("127.0.0.1"))
	defer a.StopSharing()
	raw, e := a.DemoInvitation()
	check(e)
	check(b.PairModel(raw))
	m := b.remoteModels()[0]
	id := a.Devices().Granted[0]
	check(b.NameDevice(id, " 家里的 Mac mini "))
	raw, e = a.UsageInvitation()
	check(e)
	check(b.PairUsage(raw))
	if b.remoteModels()[0].ID != m.ID || !strings.Contains(b.remoteModels()[0].Source.Label, "家里的 Mac mini") {
		t.Fatal("renaming changed model identity")
	}
	for _, g := range a.Devices().Granted {
		if b.Devices().Names[g] != "家里的 Mac mini" || a.Devices().Names[g] != "" {
			t.Fatal("invalid alias scope")
		}
	}
	if b.NameDevice(id, strings.Repeat("x", 33)) == nil {
		t.Fatal("long name")
	}
	for g := range b.Devices().Sources {
		check(b.ForgetDevice(g))
	}
	if len(b.devices.names) != 0 || b.NameDevice(id, "old") == nil {
		t.Fatal("stale name")
	}
}

func TestRememberDevice(t *testing.T) {
	tempDB(t)
	a, b := new(Desktop), new(Desktop)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(a.StartSharing("127.0.0.1"))
	defer a.StopSharing()
	raw, e := a.DemoInvitation()
	must(e)
	must(b.PairModel(raw))
	id := a.Devices().Granted[0]
	must(b.RememberDevice(id, true))
	must(b.NameDevice(id, "mini"))
	raw, e = a.UsageInvitation()
	must(e)
	must(b.PairUsage(raw))
	c := new(Desktop)
	must(c.restoreLinks())
	if v := c.Devices(); len(v.Sources) != 1 || v.Names[id] != "mini" || !v.Remembered[id] {
		t.Fatal(v)
	}
	m := c.remoteModels()[0]
	if c.Devices().Expires[id] <= 0 || c.Devices().Expires[id] != b.Devices().Expires[id] {
		t.Fatal("expiry changed")
	}
	if c.CheckRemoteModel(m.ID) != "ready" {
		t.Fatal("not restored")
	}
	a.RevokeDevice(id)
	if c.CheckRemoteModel(m.ID) != "revoked" {
		t.Fatal("revoked grant reused")
	}
	must(c.ForgetDevice(id))
	d := new(Desktop)
	must(d.restoreLinks())
	if len(d.Devices().Sources) != 0 {
		t.Fatal("forgotten grant restored")
	}
}

func TestBackfill(t *testing.T) {
	tempDB(t)
	d := new(Desktop)
	exit := uuid.NewString()
	h, e := peer.Listen("127.0.0.1:0", func(g peer.Grant, w http.ResponseWriter, r *http.Request) {
		day := r.URL.Query().Get("day")
		json.NewEncoder(w).Encode(deviceusage.Snapshot{Day: day, Version: 1, Revision: 1, Exit: exit, Buckets: []deviceusage.Bucket{{Origin: exit, Totals: deviceusage.Totals{Requests: 2}}}})
	})
	if e != nil {
		t.Fatal(e)
	}
	defer h.Close()
	raw, _ := h.Invite(peer.Scope{Usage: true})
	if e = d.PairUsage(raw); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	for range 7 {
		day := d.backfillDay(now)
		if day == "" {
			t.Fatal("missing date")
		}
		v, e := d.SyncUsage(day)
		if e != nil || v.Report.Total.Requests != 2 {
			t.Fatal(v, e)
		}
	}
	if d.backfillDay(now) != "" {
		t.Fatal("duplicate backfill")
	}
	h.Revoke(h.Grants()[0].ID)
	for n := 1; n <= 7; n++ {
		v, e := d.SyncUsage(now.AddDate(0, 0, -n).Format(time.DateOnly))
		if e != nil || v.Report.Total.Requests != 2 {
			t.Fatal(v, e)
		}
	}
}

func TestTaskSharing(t *testing.T) {
	a, _, m := buddyFixture(t, "http://127.0.0.1:12345")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(a.StartUnified(freeCatalogPort(t)))
	must(a.StartSharing("127.0.0.1"))
	defer a.StopSharing()
	id, e := a.CreateRun("check", "codex", m, 3, 0)
	must(e)
	b := new(Desktop)
	raw, e := a.TaskInvitation()
	must(e)
	must(b.PairTasks(raw))
	grant := a.Devices().Granted[0]
	tasks, e := b.PeerTasks(grant)
	must(e)
	if len(tasks) != 1 || tasks[0].ID != id {
		t.Fatal(tasks)
	}
	l := b.devices.links[grant]
	res, e := l.Do(t.Context(), "GET", "/usage", nil)
	must(e)
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("unexpected access")
	}
	a.RevokeDevice(grant)
	if _, e = b.PeerTasks(grant); e == nil {
		t.Fatal("revoked")
	}
}
