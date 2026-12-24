package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Two independent, temporary stores. Exchange invitations over a private pipe
// only. All inference in this test terminates in the loopback HTTP fixture.
func TestDeviceResourceFlow(t *testing.T) {
	tempDB(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("SEIKO_TEST_RESOURCE_HOST") == "1" {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event: response.completed\ndata: "+`{"type":"response.completed","response":{"status":"completed","usage":{"input_tokens":2,"output_tokens":1}}}`+"\n\n")
		}))
		defer up.Close()
		host, _, mid := buddyFixture(t, up.URL)
		must(host.StartUnified(freeCatalogPort(t)))
		must(host.StartPersistentSharing("127.0.0.1"))
		defer host.StopSharing()
		var modelGrant string
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			var reply string
			var err error
			switch in.Text() {
			case "model":
				reply, err = host.LimitedInvitation([]string{mid}, 3)
			case "offline":
				modelGrant = host.Devices().Granted[0]
				err = host.suspendSharing()
			case "restore":
				err = host.restoreSharing()
			case "revoke":
				if *host.Devices().Details[modelGrant].Used != 2 {
					t.Fatal("probes consumed grant")
				}
				host.RevokeDevice(modelGrant)
				host.Stop() // Flush the only billable copy before issuing a usage snapshot.
			case "usage":
				reply, err = host.UsageInvitation()
			default:
				t.Fatal("unexpected instruction")
			}
			must(err)
			fmt.Println(reply)
		}
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDeviceResourceFlow$")
	cmd.Env = append(os.Environ(), "SEIKO_TEST_RESOURCE_HOST=1")
	input, err := cmd.StdinPipe()
	must(err)
	output, err := cmd.StdoutPipe()
	must(err)
	must(cmd.Start())
	defer func() {
		input.Close()
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}()
	in := bufio.NewScanner(output)
	instruct := func(phase string) string {
		t.Helper()
		_, err := fmt.Fprintln(input, phase)
		must(err)
		if !in.Scan() {
			t.Fatal("host stopped during", phase)
		}
		return in.Text()
	}
	d := new(Desktop)
	defer d.Stop()
	must(d.PairModel(instruct("model")))
	m := d.remoteModels()[0]
	must(d.StartUnified(freeCatalogPort(t)))
	invoke := func() {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "POST", "http://"+d.address+"/v1/responses", strings.NewReader(`{"model":"`+m.ID+`","input":"ping","stream":true}`))
		must(err)
		req.Header.Set("Authorization", "Bearer "+d.AccessKey())
		resp, err := http.DefaultClient.Do(req)
		must(err)
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		must(err)
		if resp.StatusCode != 200 || !strings.Contains(string(body), "response.completed") {
			t.Fatal("did not complete", resp.StatusCode)
		}
	}
	probe := func(want string) {
		t.Helper()
		if got := d.CheckRemoteModel(m.ID); got != want {
			t.Fatalf("expected %s, got %s", want, got)
		}
	}
	day := time.Now().UTC().Format(time.DateOnly)
	probe("ready")
	invoke()
	instruct("offline")
	probe("offline")
	instruct("restore")
	probe("ready")
	invoke()
	instruct("revoke")
	probe("revoked")
	d.Stop()
	// Pair twice with the same exit, then synchronize twice. Neither the
	// local relay, duplicate grants nor repeated fetches can add another copy.
	for range 2 {
		must(d.PairUsage(instruct("usage")))
	}
	days := []string{day}
	if today := time.Now().UTC().Format(time.DateOnly); today != day {
		days = append(days, today)
	}
	for range 2 {
		var requests, tokens int64
		for _, date := range days {
			out, err := d.SyncUsage(date)
			must(err)
			r := out.Report
			if len(out.Sources) != 2 || len(r.Exits) != 2 || r.Exits[r.Local].Requests != 0 || r.Origins[r.Local].Requests != r.Total.Requests {
				t.Fatal("wrong origin or exit")
			}
			for id, s := range out.Sources {
				if s.Problem != "" || s.Exit == r.Local || d.Devices().Details[id].SyncedAt == 0 {
					t.Fatal("missing sync evidence")
				}
			}
			requests += r.Total.Requests
			tokens += r.Total.Tokens
		}
		if requests != 2 || tokens != 6 {
			t.Fatalf("expected 2 requests, 6 tokens; got %d, %d", requests, tokens)
		}
	}
}
