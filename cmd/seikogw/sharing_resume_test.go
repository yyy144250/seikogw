package main

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestSharingResume(t *testing.T) {
	tempDB(t)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	a, b := new(Desktop), new(Desktop)
	must(a.StartPersistentSharing("127.0.0.1"))
	raw, e := a.DemoInvitation()
	must(e)
	must(b.PairModel(raw))
	id := a.Devices().Granted[0]
	link := b.devices.links[id]
	res, e := link.Do(t.Context(), http.MethodPost, "/v1/responses", nil)
	must(e)
	res.Body.Close()
	raw, e = a.TaskInvitation()
	must(e)
	must(b.PairTasks(raw))
	raw, e = a.UsageInvitation()
	must(e)
	must(b.PairUsage(raw))
	before := a.Devices()
	if before.Until < time.Now().Add(29*24*time.Hour).Unix() || len(before.Granted) != 3 {
		t.Fatal(before)
	}
	must(a.suspendSharing())
	path, _ := databasePath()
	f, e := os.Stat(path + ".sharing.json")
	must(e)
	if f.Mode().Perm() != 0600 {
		t.Fatal(f.Mode())
	}
	c := new(Desktop)
	must(c.restoreSharing())
	defer c.StopSharing()
	v := c.Devices()
	if !v.Persistent || v.Address != before.Address || v.Until != before.Until || len(v.Granted) != 2 || v.Requests[id] != before.Requests[id] || c.devices.host.Grants() == nil {
		t.Fatal(v)
	}
	if b.CheckRemoteModel(b.remoteModels()[0].ID) != "ready" {
		t.Fatal("pairing lost")
	}
	c.RevokeDevice(id)
	must(c.suspendSharing())
	must(c.restoreSharing())
	if len(c.Devices().Granted) != 1 || b.CheckRemoteModel(b.remoteModels()[0].ID) != "revoked" {
		t.Fatal("revocation lost")
	}
	c.StopSharing()
	must(c.suspendSharing())
	must(c.restoreSharing())
	if c.Devices().Address != "" {
		t.Fatal("reopened")
	}
}
