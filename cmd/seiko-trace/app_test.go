package main

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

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
