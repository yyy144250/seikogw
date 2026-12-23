package main

import (
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/deviceusage"
	"net/http"
	"testing"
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
