package main

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yyy144250/seikogw/internal/tracedb"
)

func TestReportMissingSteps(t *testing.T) {
	totals := tracedb.Totals{Calls: 1, Priced: 1, CostUSD: .001}
	var out bytes.Buffer
	if err := writeReport(&out, tracedb.Report{
		Stats: tracedb.Stats{Totals: totals, Dropped: 1, Runs: 1, OK: 1},
		Rows:  []tracedb.Row{{Totals: totals, Dropped: 1}},
	}, false); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "$0.001（部分）") != 2 {
		t.Fatal(out.String())
	}
}

func TestAppCLI(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	t.Setenv("SEIKO_TRACE_DB", filepath.Join(t.TempDir(), "trace.db"))
	var out bytes.Buffer
	run := func(line string, ok bool) string {
		t.Helper()
		out.Reset()
		err := application(ctx, strings.Fields(line), &out, io.Discard)
		if (err == nil) != ok {
			t.Fatalf("%s: %v", line, err)
		}
		return strings.TrimSpace(out.String())
	}
	const app = " -app review-agent -env demo"
	key := run("init"+app, true)
	if len(key) != 64 {
		t.Fatal("expected scoped key")
	}
	run("init"+app, false)
	if key == run("init"+app+" -rotate", true) {
		t.Fatal("unchanged key")
	}
	const price = "price" + app + " -provider openai -model demo-mini -input 2 -cached 1"
	run(price, false)
	run(price+" -output 4", true)
	run("serve -addr 0.0.0.0:0", false)
	cancel()
	if !strings.HasPrefix(run("serve -addr 127.0.0.1:0", true), "http://127.0.0.1:") {
		t.Fatal("missing endpoint")
	}
}
