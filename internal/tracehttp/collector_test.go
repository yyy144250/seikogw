package tracehttp

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/tracedb"
	"github.com/yyy144250/seikogw/pkg/apptrace"
)

func TestLocalIngest(t *testing.T) {
	db, err := tracedb.Open(filepath.Join(t.TempDir(), "traces.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, addr := range []string{"0.0.0.0:0", ":0", "localhost:0", "[::]:0"} {
		if c, err := Start(db, addr); err == nil {
			c.Close()
			t.Fatal("bad bind", addr)
		}
	}
	c, err := Start(db, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	run := apptrace.Run{Scope: apptrace.Scope{App: "demo", Environment: "test"}, Version: 1, TraceID: "11111111111111111111111111111111", Name: "review", Status: "unknown", StartedAt: time.Now().UnixMilli(), Spans: []apptrace.Span{}}
	key, err := db.Register(t.Context(), run.Scope, false)
	if err != nil {
		t.Fatal(err)
	}
	send := func(b []byte, token string, want int) {
		t.Helper()
		req, _ := http.NewRequest("POST", c.Endpoint()+"/v1/runs", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want || len(body) > 0 {
			t.Fatalf("got %d want %d, %d bytes", resp.StatusCode, want, len(body))
		}
	}
	raw, _ := json.Marshal(run)
	send(raw, "", 401)
	send(raw, strings.Repeat("0", 64), 401)
	send(bytes.Replace(raw, []byte("demo"), []byte("other"), 1), key, 401)
	send(bytes.Repeat([]byte{'a'}, apptrace.MaxBytes+1), key, 413)
	send([]byte(`{"content":"private"}`), key, 400)
	send(raw, key, 201)
	send(raw, key, 200)
	send(bytes.Replace(raw, []byte("unknown"), []byte("ok"), 1), key, 409)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if resp, err := http.Get(c.Endpoint()); err == nil {
		resp.Body.Close()
		t.Fatal("still listening")
	}
}
