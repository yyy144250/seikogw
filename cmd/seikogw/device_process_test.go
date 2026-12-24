package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/deviceusage"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Each process owns a different SQLite database and export identity.
// Exchange the single-use invitation via a pipe, never command arguments.
func TestUsageAcrossProcesses(t *testing.T) {
	tempDB(t)
	const day = "2026-12-23"
	date, _ := time.Parse(time.DateOnly, day)
	child := os.Getenv("SEIKOGW_TEST_SHARE_CHILD") == "1"
	db, e := openStore()
	if e != nil {
		t.Fatal(e)
	}
	j := db.Journal()
	count := 3
	if child {
		count = 7
	}
	for i := range count {
		j.Record(insight.Event{At: date.UnixMilli(), ID: fmt.Sprint(i), Model: "private-test-model", Attempts: 1, Known: true, Input: 2, Output: 3})
	}
	j.Close()
	d := new(Desktop)
	if child {
		if e = d.StartSharing("127.0.0.1"); e != nil {
			t.Fatal(e)
		}
		defer d.StopSharing()
		code, e := d.UsageInvitation()
		if e != nil {
			t.Fatal(e)
		}
		fmt.Println(code)
		io.Copy(io.Discard, os.Stdin)
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestUsageAcrossProcesses$")
	cmd.Env = append(os.Environ(), "SEIKOGW_TEST_SHARE_CHILD=1")
	stdin, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		stdin.Close()
		if e := cmd.Wait(); e != nil {
			t.Error(e)
		}
	}()
	code, e := bufio.NewReader(stdout).ReadString('\n')
	if e != nil {
		t.Fatal(e)
	}
	if e = d.PairUsage(code); e != nil {
		t.Fatal(e)
	}
	for id := range d.Devices().Sources {
		if e = d.RememberDevice(id, true); e != nil {
			t.Fatal(e)
		}
	}
	for range 2 {
		d = new(Desktop)
		if e = d.restoreLinks(); e != nil {
			t.Fatal(e)
		}
		v, e := d.SyncUsage(day)
		if e != nil {
			t.Fatal(e)
		}
		r := v.Report
		if len(r.Origins) != 2 || r.Origins[r.Local].Requests != 3 || len(r.Exits) != 2 || r.Exits[r.Local].Requests != 3 || r.Total.Requests != 10 || r.Total.Tokens != 50 {
			t.Fatal(v)
		}
		var s deviceusage.Snapshot
		if strings.Contains(r.Export, "private-test-model") || json.Unmarshal([]byte(r.Export), &s) != nil || len(s.Buckets) != 1 || s.Buckets[0].Requests != 3 {
			t.Fatal("export mixed external or raw records")
		}
	}
}
