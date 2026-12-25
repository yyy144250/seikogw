package extensionbridge

import (
	"context"
	"encoding/json"
	"github.com/yyy144250/seikogw/internal/extensions"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func call(id string) string {
	return `{"type":"call","id":"` + id + `","method":"usage.summary","params":{"period":"7d"}}`
}
func start(t *testing.T, s Session) (chan string, func() result) {
	t.Helper()
	in, out := make(chan string, 20), make(chan string, 20)
	s.Reply = func(v string) { out <- v }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.Serve(ctx, in) }()
	t.Cleanup(func() { cancel(); <-done })
	return in, func() result {
		t.Helper()
		select {
		case v := <-out:
			var r result
			if json.Unmarshal([]byte(v), &r) != nil || r.Type != "result" || strings.Contains(v, "private") {
				t.Fatal(v)
			}
			return r
		case <-time.After(time.Second):
			t.Fatal("no response")
			return result{}
		}
	}
}
func TestProtocol(t *testing.T) {
	var count atomic.Int32
	var allowed atomic.Bool
	in, read := start(t, Session{Allowed: func(p string) bool { return p == "" || p == extensions.UsageSummary && allowed.Load() }, Query: func(ctx context.Context, p string) (Summary, error) {
		count.Add(1)
		cost := 1.0
		return Summary{Period: p, CostUSD: &cost}, nil
	}})
	in <- call("1")
	if read().Error.Code != "permission_denied" {
		t.Fatal("grant")
	}
	allowed.Store(true)
	in <- call("1")
	in <- strings.Repeat("x", 4097)
	in <- strings.Replace(call("2"), "usage.summary", "desktop.invoke", 1)
	if read().Error.Code != "invalid_params" {
		t.Fatal("method")
	}
	in <- strings.Replace(call("3"), `"period":`, `"period":"today","period":`, 1)
	if read().Error.Code != "invalid_params" {
		t.Fatal("duplicate")
	}
	in <- call("4")
	if r := read(); r.ID != "4" || r.Value.Period != "7d" || r.Value.CostUSD != nil || r.Value.CostAccess || count.Load() != 1 {
		t.Fatal(r)
	}
}
func TestLimits(t *testing.T) {
	canceled := make(chan struct{}, 3)
	in, read := start(t, Session{Allowed: func(string) bool { return true }, timeout: 100 * time.Millisecond, Query: func(ctx context.Context, _ string) (Summary, error) {
		<-ctx.Done()
		if ctx.Err() == context.Canceled {
			canceled <- struct{}{}
		}
		return Summary{}, ctx.Err()
	}})
	for _, id := range []string{"1", "2", "3", "4"} {
		in <- call(id)
	}
	if r := read(); r.ID != "4" || r.Error.Code != "rate_limited" {
		t.Fatal(r)
	}
	in <- `{"type":"cancel","id":"2"}`
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("not canceled")
	}
	for range 2 {
		if r := read(); r.ID == "2" || r.Error.Code != "timeout" {
			t.Fatal(r)
		}
	}
}
func TestRevocation(t *testing.T) {
	var lost atomic.Bool
	in, read := start(t, Session{Allowed: func(p string) bool { return p == "" || !lost.Load() }, Query: func(ctx context.Context, _ string) (Summary, error) {
		lost.Store(true)
		return Summary{Period: "private"}, nil
	}})
	in <- call("1")
	if read().Error.Code != "permission_denied" {
		t.Fatal("late data")
	}
}

func TestSessionReadBudgetAndCost(t *testing.T) {
	var count atomic.Int32
	in, read := start(t, Session{Allowed: func(string) bool { return true }, Query: func(_ context.Context, period string) (Summary, error) {
		count.Add(1)
		zero := 0.0
		return Summary{Period: period, Priced: 1, CostUSD: &zero}, nil
	}})
	for i := 1; i <= 30; i++ {
		in <- call(strconv.Itoa(i))
		r := read()
		if r.Value == nil || !r.Value.CostAccess || r.Value.CostUSD == nil || *r.Value.CostUSD != 0 {
			t.Fatal(r)
		}
	}
	in <- call("31")
	if r := read(); r.Error == nil || r.Error.Code != "rate_limited" || count.Load() != 30 {
		t.Fatal(r)
	}
}
