package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

func TestTraceDesktopJourney(t *testing.T) {
	t.Setenv("SEIKO_TRACE_DB", filepath.Join(t.TempDir(), "trace.db"))
	d := &Desktop{}
	d.traces.addr = "127.0.0.1:0"
	defer d.traces.shutdown()
	scope := apptrace.Scope{App: "review", Environment: "test"}
	var token string
	d.traces.copyKey = func(k string) error { token = k; return nil }
	if err := d.TraceRegister(scope, false); err != nil || len(token) != 64 {
		t.Fatal("registration", err)
	}
	if err := d.TraceRegister(scope, false); err == nil {
		t.Fatal("silent rotation")
	}
	d.traces.copyKey = func(string) error { return errors.New("clipboard unavailable") }
	if err := d.TraceRegister(scope, true); err == nil {
		t.Fatal("clipboard failure")
	}
	price := apptrace.Price{Input: 2, Cached: 1, Output: 4}
	if err := d.TraceSetPrice(scope, "openai", "demo-mini", price); err != nil {
		t.Fatal(err)
	}
	if p, err := d.TracePrices(scope); err != nil || len(p) != 1 || p[0].Price != price {
		t.Fatal(p, err)
	}
	if apps, err := d.TraceApps(); err != nil || len(apps) != 1 || apps[0] != scope || d.TraceListening() {
		t.Fatal(apps, err)
	}
	if err := d.TraceListen(true); err != nil {
		t.Fatal(err)
	}
	url := d.traces.collector.Endpoint() + "/v1/runs"
	cached := int64(10)
	run := apptrace.Run{Scope: scope, Version: 1, TraceID: "1234567890abcdef1234567890abcdef", Name: "run", Status: "ok",
		StartedAt: time.Now().UnixMilli(), DurationMS: 16,
		Spans: []apptrace.Span{{ID: "1234567890abcdef", Name: "ask", Kind: "model", Provider: "openai", Model: "demo-mini", Status: "ok",
			DurationMS: 10, Usage: &apptrace.Usage{Input: 100, Output: 20, Cached: &cached}}}}
	body, _ := json.Marshal(run)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("old credential should survive failed rotation: %d", resp.StatusCode)
	}
	if err := d.TraceListen(false); err != nil || d.TraceListening() {
		t.Fatal(err)
	}
	// Query through a new Desktop after shutdown; the gateway never ran.
	viewer := &Desktop{}
	rep, err := viewer.TraceReport(tracedb.Query{Scope: scope, Days: 7})
	if err != nil || rep.Stats.Calls != 1 || rep.Stats.CostUSD != 0.00027 || len(rep.Rows) != 1 {
		t.Fatal(rep, err)
	}
	detail, err := viewer.TraceRun(scope, rep.Rows[0].TraceID)
	if err != nil || len(detail.Steps) != 1 || detail.Steps[0].Price.Input != 2 {
		t.Fatal(detail, err)
	}
	for _, v := range []any{rep, detail} {
		js, _ := json.Marshal(v)
		if bytes.Contains(js, []byte(token)) {
			t.Fatal("credential exposed")
		}
	}
}

func TestTraceShutdown(t *testing.T) {
	t.Setenv("SEIKO_TRACE_DB", filepath.Join(t.TempDir(), "trace.db"))
	d := &Desktop{}
	other, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	d.traces.addr = other.Addr().String()
	if d.TraceListen(true) == nil || d.TraceListening() {
		t.Fatal("claimed another listener")
	}
	d.traces.addr = "127.0.0.1:0"
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if err := d.TraceListen(i%2 == 0); err != nil {
				t.Error(err)
			}
			_ = d.TraceListening()
		})
	}
	wg.Wait()
	d.traces.shutdown()
	if d.TraceListening() || d.TraceListen(true) == nil {
		t.Fatal("listener survived shutdown")
	}
}
