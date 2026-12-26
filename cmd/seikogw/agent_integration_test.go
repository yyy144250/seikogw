//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yyy144250/seikogw/internal/agentdata"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

// Exercise the real process boundary with no installed agent or credentials.
func TestAgentStdio(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "seikogw")
	build := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	home, err := os.MkdirTemp("/tmp", "sgw-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(home)
	t.Setenv("HOME", home)
	path := filepath.Join(home, "synthetic.db")
	t.Setenv("SEIKOGW_DB_PATH", path)
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	j := db.Journal()
	const private = "do-not-share"
	at := time.Now().UnixMilli() - 2
	shape := insight.Measure([]byte(`{"instructions":"do-not-share","tools":[],"input":"do-not-share"}`))
	large := &insight.Shape{Version: 1, Total: 20002, Messages: 20000, Other: 2}
	tool := insight.Tool{Name: private, ID: private, Action: private, Result: private, Bytes: 5000}
	j.Record(insight.Event{ID: private, At: at - 5, Status: 502, Failure: private, AccountRef: private, Session: private, Path: private, Model: private, Requested: []insight.Tool{tool}})
	j.Record(insight.Event{ID: "reply", At: at - 3, DurationMS: 1, Inbound: shape, Session: private, Model: private, Status: 200, StreamEnd: insight.Completed, Generation: insight.GenStop, Purpose: "ordinary", Tools: []insight.Tool{tool}, Known: true, Input: 321, Priced: true, Cost: 7})
	j.Record(insight.Event{ID: "carry", At: at, DurationMS: 1, Inbound: insight.Measure([]byte(`{}`)), Session: private, Model: private, Status: 200, Purpose: "title", Tools: []insight.Tool{tool}})
	j.Record(insight.Event{ID: private + "-jump", At: at + 2, DurationMS: 1, Inbound: large, Session: private, Model: private, Status: 200, Purpose: "title"})
	j.Close()
	d := new(Desktop)
	defer d.agent.shutdown()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	trap := filepath.Join(home, "forbidden.db")
	command := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, bin, "mcp")
		cmd.Env = []string{"HOME=" + home, "SEIKOGW_DB_PATH=" + trap}
		return cmd
	}
	if out, err := command().Output(); err == nil || len(out) != 0 {
		t.Fatal("disabled proxy started or wrote to stdout")
	}
	set := func(enabled, amounts bool) {
		t.Helper()
		if _, err := d.SetAgentAccess(enabled, amounts); err != nil {
			t.Fatal(err)
		}
	}
	connect := func() *mcp.ClientSession {
		t.Helper()
		client := mcp.NewClient(&mcp.Implementation{Name: "local-test", Version: "1"}, nil)
		c, err := client.Connect(ctx, &mcp.CommandTransport{Command: command()}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	call := func(c *mcp.ClientSession, name string, args map[string]string, target any) {
		t.Helper()
		p := &mcp.CallToolParams{Name: name}
		if args != nil {
			p.Arguments = args
		}
		res, err := c.CallTool(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(res)
		if err != nil || bytes.Contains(raw, []byte(private)) || (!d.AgentAccess().Amounts && bytes.Contains(raw, []byte("usd"))) {
			t.Fatalf("unsafe report from %s", name)
		}
		if target == nil {
			if !res.IsError || res.StructuredContent != nil {
				t.Fatalf("expected denied call: %s", name)
			}
			return
		}
		data, err := json.Marshal(res.StructuredContent)
		if err != nil || res.IsError || res.StructuredContent == nil || json.Unmarshal(data, target) != nil {
			t.Fatalf("invalid %s result: %s", name, raw)
		}
	}
	set(true, true)
	a := connect()
	defer a.Close()
	list, err := a.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 5 {
		t.Fatal(list, err)
	}
	var usage agentdata.Daily
	call(a, "today_usage", nil, &usage)
	if usage.Total.USD == nil || *usage.Total.USD != 7 {
		t.Fatal(usage)
	}
	var sessions agentdata.Sessions
	call(a, "today_sessions", nil, &sessions)
	if len(sessions.Top) != 1 || sessions.Top[0].Opportunity == nil || sessions.Top[0].Opportunity.RepeatedBytes != 5000 {
		t.Fatal(sessions)
	}
	verify := func(c *agentdata.Context) {
		t.Helper()
		if c == nil || c.Requests != 4 || c.Measured != 3 || c.Total != int64(shape.Total+2+large.Total) || c.Peak != large.Total || c.Latest != large.Total || c.Parts == nil || c.Parts.Instructions != int64(shape.Instructions) || c.Parts.Results != 0 {
			t.Fatalf("short or inconsistent context: %+v", c)
		}
		g := c.Adjacent
		if g == nil || g.Compared != 2 || g.Increases != 1 || g.Decreases != 1 || g.Rise == nil || g.Rise.Bytes != 20000 || g.Fall == nil || g.Fall.Bytes != 2-shape.Total || g.Fall.Part != "other" || g.Fall.PartBytes != 2-shape.Other {
			t.Fatalf("unexpected adjacent changes: %+v", g)
		}
		if len(c.Advice) != 1 || c.Advice[0].Trend != "uncertain" || c.Advice[0].Action != "observe_next_requests" ||
			c.Advice[0].Followups == nil || *c.Advice[0].Followups != 0 {
			t.Fatalf("unexpected context advice: %+v", c.Advice)
		}
	}
	verify(sessions.Top[0].Context)
	ref := map[string]string{"ref": sessions.Top[0].Ref}
	var review agentdata.Review
	call(a, "session_review", ref, &review)
	verify(review.Context)
	if review.Tools.Matched != 1 || review.Full.Input == nil || *review.Full.Input != 321 {
		t.Fatal(review)
	}
	if o := review.Opportunity; o == nil || o.Kind != "tool_carry" || o.Action != "limit_tool_output" {
		t.Fatal(o)
	}
	var failures agentdata.Failures
	call(a, "recent_failures", nil, &failures)
	if len(failures.Rows) != 1 || failures.Rows[0].Status != 502 {
		t.Fatal(failures)
	}
	var progress agentdata.Progress
	call(a, "failure_progress", map[string]string{"ref": failures.Rows[0].Ref}, &progress)
	if progress.Evidence == nil || progress.Evidence.Replies != 1 {
		t.Fatal(progress)
	}
	call(a, "today_usage", map[string]string{"sql": private}, nil)
	call(a, "session_review", map[string]string{"ref": ref["ref"], "mark": "true"}, nil)
	if v := d.AgentAccess(); v.Clients != 1 || v.Calls != 5 {
		t.Fatal(v)
	}
	if v, err := d.SetAgentAmounts(false); err != nil || v.Amounts || !v.Enabled {
		t.Fatal(v, err)
	}
	call(a, "today_usage", nil, nil)
	b := connect()
	defer b.Close()
	call(b, "session_review", ref, nil)
	call(b, "today_usage", nil, &agentdata.Daily{})
	sessions = agentdata.Sessions{}
	call(b, "today_sessions", nil, &sessions)
	if len(sessions.Top) != 1 || sessions.Top[0].Opportunity == nil {
		t.Fatal(sessions)
	}
	verify(sessions.Top[0].Context)
	set(false, false)
	call(b, "today_usage", nil, nil)
	set(true, false)
	call(b, "today_usage", nil, nil)
	c := connect()
	defer c.Close()
	call(c, "today_usage", nil, &agentdata.Daily{})
	if _, err := os.Stat(trap); !os.IsNotExist(err) {
		t.Fatal("proxy accessed database")
	}
}
