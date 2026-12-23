package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"testing"
)

func TestOfflineReport(t *testing.T) {
	tempDB(t)
	const day = "2026-12-23"
	d := new(Desktop)
	a, e := d.OfflineUsage(day, nil)
	if e != nil {
		t.Fatal(e)
	}
	peer := uuid.NewString()
	sample := deviceusage.Snapshot{Day: day, Exit: peer, Version: 1, Revision: 2, Buckets: []deviceusage.Bucket{{Origin: peer, Totals: deviceusage.Totals{Requests: 5}}}}
	raw, _ := json.Marshal(sample)
	v, e := d.OfflineUsage(day, []string{string(raw), string(raw)})
	if e != nil || v.Local != a.Local || v.Total.Requests != 5 || len(v.Exits) != 2 {
		t.Fatal(e, v)
	}
	var local deviceusage.Snapshot
	if json.Unmarshal([]byte(v.Export), &local) != nil || len(local.Buckets) != 0 || local.Revision != 2 {
		t.Fatal(local)
	}
	for _, raw := range []string{a.Export, "null", `{"secret":"unrelated"}`} {
		if _, e := d.OfflineUsage(day, []string{raw}); e == nil {
			t.Fatal("invalid snapshot accepted")
		}
	}
	v, e = d.OfflineUsage(day, nil)
	if e != nil || v.Total.Requests != 0 {
		t.Fatal("external records persisted")
	}
}
