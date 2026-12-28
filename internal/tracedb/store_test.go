package tracedb

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/pkg/apptrace"
)

func example(i int) apptrace.Run {
	n := int64(400)
	return apptrace.Run{Version: 1, Scope: apptrace.Scope{App: "reader", Environment: "test"}, TraceID: fmt.Sprintf("%032x", i),
		Name: "inspect", Status: "ok", StartedAt: time.Now().UnixMilli(), DurationMS: 12,
		Spans: []apptrace.Span{{ID: "1111111111111111", Name: "check", Kind: "tool", Status: "ok"},
			{ID: "2222222222222222", Name: "summarize", ParentID: "1111111111111111", Kind: "model", Provider: "openai", Model: "demo-mini", Status: "ok", DurationMS: 10, Usage: &apptrace.Usage{Input: 1000, Output: 100, Cached: &n}}}}
}
func journal(t *testing.T) (*Store, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "project?#", "traces.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	key, err := s.Register(t.Context(), example(1).Scope, false)
	if err != nil {
		t.Fatal(err)
	}
	return s, key, path
}
func TestImmutableRuns(t *testing.T) {
	ctx := t.Context()
	s, key, path := journal(t)
	r := example(1)
	r.Spans[1].RequestID = "ab111111-1234-1234-1234-123456781234"
	if _, err := s.Register(ctx, r.Scope, false); !errors.Is(err, ErrExists) {
		t.Fatal(err)
	}
	if err := s.SetPrice(ctx, r.Scope, "openai", "demo-mini", apptrace.Price{Input: 2, Cached: 1, Output: 4}); err != nil {
		t.Fatal(err)
	}
	if new, err := s.Insert(ctx, key, r); !new || err != nil {
		t.Fatal(new, err)
	}
	if err := s.SetPrice(ctx, r.Scope, "openai", "demo-mini", apptrace.Price{}); err != nil {
		t.Fatal(err)
	}
	if new, err := s.Insert(ctx, key, r); new || err != nil {
		t.Fatal(new, err)
	}
	other := r.Scope
	other.Environment = "live"
	k, err := s.Register(ctx, other, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Insert(ctx, k, r); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	if _, err = s.Run(ctx, other, r.TraceID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if _, err = s.Register(ctx, r.Scope, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Insert(ctx, key, r); !errors.Is(err, ErrDenied) {
		t.Fatal(err)
	}
	s.Close()
	b, _ := os.ReadFile(path)
	if bytes.Contains(b, []byte(key)) {
		t.Fatal("plaintext token")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	d, err := reopened.Run(ctx, r.Scope, r.TraceID)
	if err != nil || len(d.Steps) != 2 || d.Steps[1].CostUSD == nil || *d.Steps[1].CostUSD != 0.002 || d.Steps[1].Price.Input != 2 {
		t.Fatal(d, err)
	}
	js, _ := json.Marshal(d)
	if !bytes.Contains(js, []byte(`"costUsd":0.002`)) || bytes.Contains(js, []byte(key)) || bytes.Count(js, []byte(`"spans"`)) != 1 {
		t.Fatal(string(js))
	}
}
func TestConcurrentRetry(t *testing.T) {
	s, key, path := journal(t)
	peer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	ctx := context.Background()
	r := example(1)
	r.Spans[1].RequestID = "ab111111-1234-1234-1234-123456781234"
	var inserted atomic.Int32
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			new, err := []*Store{s, peer}[i%2].Insert(ctx, key, r)
			if err != nil {
				t.Error(err)
			}
			if new {
				inserted.Add(1)
			}
		})
	}
	wg.Wait()
	if inserted.Load() != 1 {
		t.Fatal(inserted.Load())
	}
	r.Status = "error"
	if _, err = s.Insert(ctx, key, r); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	r.TraceID = example(2).TraceID
	if _, err = s.Insert(ctx, key, r); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err = s.Run(ctx, r.Scope, r.TraceID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("partial write", err)
	}
	r.Spans[1].RequestID = ""
	if _, err = s.Insert(ctx, key, r); err != nil {
		t.Fatal(err)
	}
}
func TestOpenUnrelatedDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "other.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE other(x)"); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(path); err == nil {
		s.Close()
		t.Fatal("accepted unrelated database")
	}
}
