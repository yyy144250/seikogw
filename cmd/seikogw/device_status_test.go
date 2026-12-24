package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/peer"
)

// No catalog lookup, provider or real device. Two isolated desktop objects,
// one pinned loopback transport and temporary settings for this process.
func TestDeviceCenter(t *testing.T) {
	tempDB(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	host, client := new(Desktop), new(Desktop)
	if host.Devices().Address != "" || host.Devices().Advertised {
		t.Fatal("sharing enabled")
	}
	must(host.NameDevice("local", " 本机自定义名称 "))
	if new(Desktop).Devices().LocalName != "本机自定义名称" || host.NameDevice("local", "a\nb") == nil {
		t.Fatal("local name")
	}
	must(host.StartPersistentSharing("127.0.0.1"))
	defer host.StopSharing()
	raw, err := host.devices.host.Invite(peer.Scope{Models: []string{demoModel}, Limit: 2})
	must(err)
	must(client.PairModel(raw))
	m := client.remoteModels()[0]
	id := host.Devices().Granted[0]
	must(host.NameDevice("guest/"+id, "仅本次备注"))
	must(client.NameDevice(id, "共享端"))
	if client.Devices().Names[id] != "共享端" || host.Devices().Names[id] != "仅本次备注" {
		t.Fatal("names leaked")
	}
	probe := func(want string) {
		t.Helper()
		if status := client.CheckRemoteModel(m.ID); status != want {
			t.Fatalf("probe %s, want %s", status, want)
		}
	}
	probe("ready")
	info := client.Devices().Details[id]
	if info.PairedAt <= 0 || info.SeenAt <= 0 || info.ServiceID != host.Devices().ServiceID || info.Limit != 2 || info.Used == nil || *info.Used != 0 {
		t.Fatal(info)
	}
	permissions := host.Devices().Details[id]
	if permissions.Origin == "" || permissions.LastCall != 0 {
		t.Fatal("checks counted as calls")
	}
	data, err := json.Marshal(client.Devices())
	must(err)
	if strings.Contains(string(data), client.devices.links[id].Save("").Token) || strings.Contains(string(data), "仅本次备注") {
		t.Fatal("private data in status")
	}
	must(host.PauseDevice(id, true))
	probe("suspended")
	post := func(want int) {
		t.Helper()
		r, err := client.devices.links[id].Do(t.Context(), http.MethodPost, "/v1/responses", nil)
		must(err)
		r.Body.Close()
		if r.StatusCode != want {
			t.Fatalf("got %d want %d", r.StatusCode, want)
		}
	}
	post(http.StatusLocked)
	if *host.Devices().Details[id].Used != 0 {
		t.Fatal("pause consumed budget")
	}
	must(host.suspendSharing())
	probe("offline")
	if client.Devices().Details[id].FailedAt == 0 {
		t.Fatal("missing disconnect")
	}
	must(host.restoreSharing())
	probe("suspended")
	if client.Devices().Details[id].RecoveredAt == 0 {
		t.Fatal("missing recovery")
	}
	must(host.PauseDevice(id, false))
	probe("ready")
	// Invalid demo bodies are admitted but never contact a model.
	post(http.StatusBadRequest)
	probe("ready")
	if *client.Devices().Details[id].Used != 1 || host.Devices().Details[id].LastCall <= 0 {
		t.Fatal("missing grant usage")
	}
	post(http.StatusBadRequest)
	probe("exhausted")
	host.RevokeDevice(id)
	probe("revoked")
	if !client.Devices().Details[id].Revoked || host.PauseDevice(id, false) == nil {
		t.Fatal("revoked connection")
	}
	must(client.ForgetDevice(id))
	if len(client.Devices().Details) != 0 {
		t.Fatal("stale connection")
	}
}
