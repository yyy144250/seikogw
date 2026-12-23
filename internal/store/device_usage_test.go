package store

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/insight"
)

func TestOfflineDevices(t *testing.T) {
	a, b := uuid.NewString(), uuid.NewString()
	date := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	day := date.Format(time.DateOnly)
	summaries := deviceusage.Day{}
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, id := range []string{a, b} {
		db, e := Open(filepath.Join(t.TempDir(), "db"))
		check(e)
		n := 10
		if id == b {
			n = 20
		}
		var batch []insight.Event
		for j := 0; j < n+3; j++ {
			v := insight.Event{At: date.UnixMilli(), ID: fmt.Sprint(j), Model: "private-model", Attempts: 1, Known: true, Input: 3, Cached: 1, Output: 2, Priced: true, Cost: 0.5}
			if j >= n {
				v.OriginDevice = a
				v.RelayOnly = id == a
			}
			if j == n {
				v.Attempts++
			}
			batch = append(batch, v)
		}
		batch = append(batch, insight.Event{ID: "next", At: date.Add(24 * time.Hour).UnixMilli()})
		check(db.write(batch))
		s, e := db.DeviceDay(id, date, 2)
		check(e)
		check(db.Close())
		data, e := json.Marshal(s)
		check(e)
		if strings.Contains(string(data), "private") {
			t.Fatal("model exported")
		}
		ok, e := summaries.Merge(day, s)
		check(e)
		if !ok {
			t.Fatal("not applied")
		}
		ok, e = summaries.Merge(day, s)
		check(e)
		if ok {
			t.Fatal("duplicate")
		}
		s.Revision = 1
		s.Buckets = []deviceusage.Bucket{}
		ok, e = summaries.Merge(day, s)
		check(e)
		if ok {
			t.Fatal("stale")
		}
	}
	origin, exit := summaries.Report(true), summaries.Report(false)
	total := origin[a]
	total.Add(origin[b])
	if origin[a].Requests != 13 || origin[b].Requests != 20 || exit[a].Requests != 10 || exit[b].Requests != 23 || total.Tokens != 165 || total.Attempts != 34 || total.Cost != 16.5 {
		t.Fatal(total, origin, exit)
	}
	bad := summaries[a]
	bad.Revision++
	bad.Buckets = append(bad.Buckets, bad.Buckets[0])
	if _, e := summaries.Merge(day, bad); e == nil || summaries[a].Revision != 2 {
		t.Fatal("duplicate bucket")
	}
}
