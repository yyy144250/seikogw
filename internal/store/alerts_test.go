package store

import (
	"github.com/yyy144250/seikogw/internal/insight"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestAlertsWindow(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "alert.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	now := time.Now()
	var rows []insight.Event
	for i, status := range []int{401, 401, 502, 502, 502, 429, 429} {
		r := insight.Event{ID: strconv.Itoa(i), At: now.UnixMilli() - int64(i), Status: status, Model: "demo", Client: "codex", Purpose: "title", Attempts: 1}
		if i == 5 {
			r.RelayOnly = true
		}
		if i == 6 {
			r.At -= 700000
		}
		rows = append(rows, r)
	}
	if e = s.write(rows); e != nil {
		t.Fatal(e)
	}
	p, e := s.Alerts(0, now)
	if e != nil || len(p.Items) != 1 || p.Items[0].Count != 2 || p.Items[0].Category != "auth" {
		t.Fatal(p, e)
	}
	if next, e := s.Alerts(p.Snapshot, now); e != nil || next != nil {
		t.Fatal(next, e)
	}
	if next, e := s.Alerts(0, now.Add(11*time.Minute)); e != nil || len(next.Items) != 0 {
		t.Fatal(next, e)
	}
}

func TestAlertsWindowScope(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now()
	var rows []insight.Event
	for _, account := range []string{"one", "two"} {
		for i, age := range []int64{200, 210, 599999} {
			rows = append(rows, insight.Event{ID: account + strconv.Itoa(i), At: now.UnixMilli() - age, Model: "m", Status: 502, AccountRef: account, Client: "codex", Attempts: 1})
		}
	}
	if err := s.write(rows); err != nil {
		t.Fatal(err)
	}
	p, err := s.Alerts(0, now)
	if err != nil || len(p.Items) != 2 || p.Items[0].Key == p.Items[1].Key || p.Expires != now.UnixMilli()+2 {
		t.Fatal(p, err)
	}
	if p, err = s.Alerts(0, now.Add(time.Second)); err != nil || len(p.Items) != 0 {
		t.Fatal(p, err)
	}
}
