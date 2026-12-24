package main

import (
	"context"
	"fmt"
	"github.com/yyy144250/seikogw/internal/routegroup"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRemoteModel(t *testing.T) {
	var calls atomic.Int32
	started, ended := make(chan struct{}), make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"model":"demo"`) || r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("unexpected model or auth")
		}
		n := calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		if n == 2 {
			close(started)
			select {
			case <-r.Context().Done():
				close(ended)
			case <-time.After(5 * time.Second):
				t.Error("upstream still running")
			}
			return
		}
		fmt.Fprint(w, "event: response.completed\ndata: "+`{"type":"response.completed","response":{"id":"resp_a","status":"completed","usage":{"input_tokens":2,"output_tokens":1}}}`+"\n\n")
	}))
	defer up.Close()
	a, _, mid := buddyFixture(t, up.URL)
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(a.StartUnified(freeCatalogPort(t)))
	check(a.StartSharing("127.0.0.1"))
	defer a.StopSharing()
	if _, e := a.ModelInvitation("group/all"); e == nil {
		t.Fatal("group shared")
	}
	raw, e := a.ModelInvitation(mid)
	check(e)
	b := new(Desktop)
	check(b.PairModel(raw))
	origin, e := usageOrigin()
	check(e)
	if a.devices.host.Grants()[0].Origin != origin {
		t.Fatal("wrong origin")
	}
	ms := b.remoteModels()
	if len(ms) != 1 || ms[0].Upstream != mid {
		t.Fatal(ms)
	}
	id := a.Devices().Granted[0]
	l := b.remoteLink(ms[0].ID)
	status := func(want string) {
		t.Helper()
		if got := b.CheckRemoteModel(ms[0].ID); got != want {
			t.Fatalf("status %s want %s", got, want)
		}
	}
	status("ready")
	if b.CheckRemoteModel(ms[0].ID+"-other") != "removed" {
		t.Fatal("wrong model")
	}
	a.Stop()
	status("paused")
	check(a.StartUnified(freeCatalogPort(t)))
	status("ready")
	if calls.Load() != 0 {
		t.Fatal("check hit upstream")
	}
	for _, url := range []string{"/usage", "/metrics"} {
		r, e := l.Do(t.Context(), "GET", url, nil)
		check(e)
		r.Body.Close()
		if r.StatusCode != 403 {
			t.Fatal(url, r.StatusCode)
		}
	}
	r, e := l.Forward(t.Context(), "/v1/responses", []byte(`{"model":"api/1/1/other","input":"x"}`))
	check(e)
	r.Body.Close()
	if r.StatusCode == 200 || calls.Load() != 0 {
		t.Fatal("unlisted model accepted")
	}
	check(b.StartUnified(freeCatalogPort(t)))
	run, e := b.CreateRun("remote", "codex", ms[0].ID, 3, 0)
	check(e)
	if b.ForgetDevice(id) == nil {
		t.Fatal("removed active task link")
	}
	check(b.EndRun(run))
	defer b.Stop()
	if _, e = b.ModelInvitation(ms[0].ID); e == nil {
		t.Fatal("second hop")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	request := func() *http.Request {
		req, e := http.NewRequestWithContext(ctx, "POST", "http://"+b.address+"/v1/responses", strings.NewReader(`{"model":"`+ms[0].ID+`","input":"ok","stream":true}`))
		check(e)
		req.Header.Set("Authorization", "Bearer "+b.AccessKey())
		return req
	}
	r, e = http.DefaultClient.Do(request())
	check(e)
	body, e := io.ReadAll(r.Body)
	r.Body.Close()
	check(e)
	if r.StatusCode != 200 || !strings.Contains(string(body), "response.completed") {
		t.Fatal(r.StatusCode, string(body))
	}
	req := request()
	done := make(chan struct{})
	go func() {
		defer close(done)
		r, e := http.DefaultClient.Do(req)
		if e == nil {
			r.Body.Close()
		}
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("missing stream")
	}
	a.RevokeDevice(id)
	status("revoked")
	select {
	case <-ended:
	case <-ctx.Done():
		t.Fatal("no cancellation")
	}
	<-done
	r, e = l.Forward(ctx, "/v1/responses", nil)
	check(e)
	r.Body.Close()
	if r.StatusCode != 401 {
		t.Fatal(r.StatusCode)
	}
	check(b.ForgetDevice(id))
	status("removed")
	if len(b.remoteModels()) != 0 {
		t.Fatal("remote still visible")
	}
	b.Stop()
	a.Stop()
	v, e := b.OfflineUsage(time.Now().UTC().Format(time.DateOnly), nil)
	check(e)
	if v.Total.Requests != 3 {
		t.Fatal("expected two exits and one denied request", v.Total)
	}
}

func TestDemoDeviceTask(t *testing.T) {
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
	if b.CheckRemoteModel(m.ID) != "ready" {
		t.Fatal("demo requires real gateway")
	}
	check(b.StartUnified(freeCatalogPort(t)))
	defer b.Stop()
	id, e := b.CreateRun("demo", "codex", m.ID, 1, 0)
	check(e)
	check(b.SendDemo(id))
	if b.runs[id].tracker.Current().Used != 1 || b.SendDemo(id) == nil {
		t.Fatal("budget not enforced")
	}
	if s := b.runs[id].stats(); s.Calls != 1 || s.Successes != 1 || s.LastStatus != 200 || s.LastMS <= 0 {
		t.Fatal("local rejection replaced remote result", s)
	}
	check(b.ExtendRun(id, 1, 5))
	check(b.SendDemo(id))
	a.RevokeDevice(a.Devices().Granted[0])
	if b.CheckRemoteModel(m.ID) != "revoked" || b.SendDemo(id) == nil {
		t.Fatal("revocation failed")
	}
	if s := b.runs[id].stats(); s.Calls != 3 || s.Successes != 2 || s.LastStatus < 400 {
		t.Fatal("missing failed call", s)
	}
	check(b.EndRun(id))
	if b.SendDemo(id) == nil {
		t.Fatal("ended task")
	}
}

func TestSharedCatalog(t *testing.T) {
	a, _, one := buddyFixture(t, "http://127.0.0.1:12345")
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(a.StartUnified(freeCatalogPort(t)))
	check(a.StartSharing("127.0.0.1"))
	defer a.StopSharing()
	for _, ids := range [][]string{nil, {one, one}, {one, "group/all"}, {one, "api/1/1/missing"}, {one, demoModel}} {
		if _, e := a.ModelInvitations(ids); e == nil {
			t.Fatal(ids)
		}
	}
	raw, e := a.ModelInvitations([]string{one, "api/1/1/other"})
	check(e)
	b := new(Desktop)
	check(b.PairModel(raw))
	ms := b.remoteModels()
	if len(ms) != 2 {
		t.Fatal(ms)
	}
	for _, m := range ms {
		if b.CheckRemoteModel(m.ID) != "ready" {
			t.Fatal(m.ID)
		}
	}
	l := b.remoteLink(ms[0].ID)
	r, e := l.Do(t.Context(), "GET", "/model/status?model=api/1/1/missing", nil)
	check(e)
	r.Body.Close()
	if r.StatusCode != 403 {
		t.Fatal(r.StatusCode)
	}
	a.RevokeDevice(l.Grant.ID)
	for _, m := range ms {
		if b.CheckRemoteModel(m.ID) != "revoked" {
			t.Fatal("incomplete revoke")
		}
	}
}

func TestShareBoundary(t *testing.T) {
	d, _, one := buddyFixture(t, "http://127.0.0.1:12345")
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	g := routegroup.Group{Name: "check", Template: "ordered", AllowPaid: true, IDs: []string{one, "api/1/1/other"}}
	check(d.ChangeGroup(g, false))
	check(d.StartUnified(freeCatalogPort(t)))
	check(d.StartSharing("127.0.0.1"))
	defer d.StopSharing()
	cfg, e := d.unified()
	check(e)
	targets := (clientGrant{IDs: []string{g.ID()}}).scoped(cfg).Policy.Targets
	if len(targets) != 2 {
		t.Fatalf("expected two group targets, got %d", len(targets))
	}
	for _, other := range []string{g.ID(), "chatgpt/account/demo", "peer/grant/" + one} {
		if _, e := d.ModelInvitations([]string{one, other}); e == nil {
			t.Fatal("unexpected grant", other)
		}
	}
}
