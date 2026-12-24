package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestProviderHealth(t *testing.T) {
	db, e := Open(filepath.Join(t.TempDir(), "health"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	const day = 86400000
	var batch []insight.Event
	add := func(r insight.Event) { r.ID = strconv.Itoa(len(batch)); batch = append(batch, r) }
	r := insight.Event{At: day, Provider: 1, Model: "group/a", Upstream: "x", Protocol: "/v1/responses", Attempts: 1, Status: 200}
	for i := 1; i <= 1200; i++ {
		r.FirstMS = float64(i)
		add(r)
	}
	r.FirstMS = 0
	r.Audit = &insight.Audit{Reported: true, Different: true, Invalid: true, TotalMismatch: true}
	add(r)
	r.Audit = nil
	r.Status = 429
	for i := 1; i <= 6; i++ {
		r.At = day + int64(i)
		add(r)
	}
	r.At = 0
	add(r)
	r.At = 2 * day
	add(r)
	r.Provider = 2
	r.At = day
	r.Status = 200
	r.Attempts = 2
	r.Known = true
	add(r)
	r.Status = 499
	add(r)
	r.Status = 200
	r.RelayOnly = true
	add(r)
	if err := db.write(batch); err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(2 * day)
	if _, err := db.ProviderHealth(0, now); err == nil {
		t.Fatal("invalid range")
	}
	v, err := db.ProviderHealth(1, now)
	if err != nil || len(v.Lines) != 2 || v.Skipped != 2 {
		t.Fatal(v, err)
	}
	a, b := v.Lines[0], v.Lines[1]
	c := a.Current
	if a.Previous.Requests != 1 || c.Requests != 1207 || c.Success != 1201 || c.FirstSamples != 1200 || c.P50 != 600 || c.P95 != 1140 || c.NameSamples != 1 || c.NameFlags != 1 || c.UsageSamples != 1 || c.UsageFlags != 1 || c.Limited != 6 || len(a.Recent) != 5 || a.Recent[0].At != day+6 || b.Current.Retried != 1 || b.Current.UsageSamples != 0 {
		t.Fatalf("%+v %+v", a, b)
	}
}
