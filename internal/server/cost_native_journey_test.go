package server

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/insight"
	"github.com/yyy144250/seikogw/internal/store"
)

func TestNativeCodexCostJourney(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// The repeated bytes count the JSON output value. The context window
	// measures the whole result item, including its type and call ID.
	output := `"` + strings.Repeat("x", 4096) + `"`
	item := `{"type":"function_call_output","call_id":"call_1","output":` + output + `}`
	body := `{"model":"gpt-demo","stream":true,"reasoning":{"effort":"high"},"input":[` + item + `]}`
	var binding CodexBinding
	binding.BindLogin("desktop", "demo", nil, nil)
	call := func(input, cached int) string {
		t.Helper()
		stream := fmt.Sprintf(`data: {"type":"response.completed","response":{"model":"gpt-demo","status":"completed","usage":{"input_tokens":%d,"input_tokens_details":{"cached_tokens":%d},"output_tokens":8,"total_tokens":%d}}}`+"\n\n", input, cached, input+8)
		peer := loginTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != codexOfficial+"/responses" || r.Header.Get("Accept") != "text/event-stream" {
				t.Fatal("expected a native streaming request")
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(stream))}, nil
		})
		// Close flushes this request and closes only the writer connection.
		writer, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		journal := writer.Journal()
		defer journal.Close()
		var cfg config.Config
		cfg.GatewayKey = "admin"
		h, _, _ := newGateway(cfg, journal, "", peer)
		req := httptest.NewRequest(http.MethodPost, CodexLoginPath+"/responses", strings.NewReader(body))
		req.Header.Set(CodexLoginHeader, "desktop")
		req.Header.Set("Authorization", "Bearer fake-login")
		req.Header.Set("ChatGPT-Account-ID", "fake-account")
		req.Header.Set("Session_id", "test-session")
		req.Header.Set("X-Codex-Turn-Metadata", `{"thread_source":"user"}`)
		rec := httptest.NewRecorder()
		binding.Handler(h, cfg.GatewayKey).ServeHTTP(rec, req)
		id := rec.Header().Get("X-Seiko-Request-ID")
		if rec.Code != 200 || rec.Body.String() != stream || id == "" || !binding.Last().Native {
			t.Fatal("native stream not recorded", rec.Code)
		}
		return id
	}

	first := call(2000, 1500)
	list, err := db.Sessions(store.SessionQuery{Request: first})
	if err != nil || list.Total != 1 {
		t.Fatal(err, list)
	}
	key := list.Rows[0].Key
	// Keep both requests strictly outside the cut millisecond.
	cut := time.Now().UnixMilli() + 1
	start, err := db.CostRecheck(key, 0, cut)
	if err != nil || start.State != "waiting" || !start.Limited || start.Snapshot != list.Snapshot ||
		start.Before.MeanCost != nil || start.Before.CacheRatio != nil {
		t.Fatal(err, start)
	}
	time.Sleep(time.Until(time.UnixMilli(cut + 1)))
	second := call(2200, 100)
	end, err := db.CostRecheck(key, start.Snapshot, cut)
	if err != nil || end.State != "ready" || !end.Limited || end.Latest <= start.Snapshot {
		t.Fatal(err, end)
	}
	for _, tc := range []struct {
		window store.CostWindow
		id     string
		input  float64
	}{{end.Before, first, 2000}, {end.After, second, 2200}} {
		w := tc.window
		if w.Samples != 1 || len(w.IDs) != 1 || w.IDs[0] != tc.id || w.MeanInput != tc.input ||
			w.Context == nil || w.Context.Total != int64(len(body)) || w.Context.Results != int64(len(item)) ||
			w.MeanResultBytes != float64(len(item)) || w.MeanCost != nil || w.CacheRatio != nil {
			t.Fatal(w)
		}
	}
	events, err := db.SessionCalls(key, end.Latest, 0)
	if err != nil || len(events) != 2 {
		t.Fatal(err, len(events))
	}
	for _, e := range events {
		if e.Client != "codex-login" || e.AccountRef != "" || e.Priced || e.Path != responsesPath ||
			e.Protocol != responsesPath || e.StreamEnd != insight.Completed || e.PurposeSource != "thread" ||
			e.Wire == nil || e.Wire.EffortReport().Incomplete {
			t.Fatal("missing or inconsistent native evidence", e.ID)
		}
	}
	review, err := db.SessionReview(key, end.Latest)
	if err != nil || review.Purposes["ordinary"] != 2 || review.Subscription.Known != 2 ||
		review.Subscription.ReadReported != 2 || review.Subscription.Cached != 1600 || review.ComparablePairs != 0 {
		t.Fatal(err, review.Purposes, review.Subscription, review.ComparablePairs)
	}
	c := review.Context
	if c.Measured != 2 || c.Requests != 2 || c.Legacy != 0 || c.Total.Total != 2*int64(len(body)) ||
		c.Total.Results != 2*int64(len(item)) || c.RepeatCount != 1 || c.RepeatBytes != int64(len(output)) ||
		c.Peak == nil || c.Peak.ID != first || c.Latest == nil || c.Latest.ID != second ||
		len(c.Repeated) != 1 || c.Repeated[0].FirstID != first || c.Repeated[0].RepeatID != second {
		t.Fatal("inconsistent context or duplicate accounting", c)
	}
	if o := review.Opportunity; o == nil || o.Kind != "tool_carry" || o.Hits != 1 ||
		o.Bytes != int64(len(output)) || o.PreviousID != first || o.ID != second {
		t.Fatal(o)
	}

	// Append a second result to the native JSON fixture, keeping the
	// first one. Its item contributes to the step; only its output value
	// contributes to any later carryover.
	extra := `{"type":"function_call_output","call_id":"call_2","output":"additional output"}`
	body = strings.TrimSuffix(body, "]}") + "," + extra + "]}"
	time.Sleep(2 * time.Millisecond)
	third := call(3300, 1800)
	latest, err := db.ActivitySnapshot()
	if err != nil {
		t.Fatal(err)
	}
	current, err := db.SessionReview(key, latest)
	if err != nil || current.Context.Growth.Rise == nil || current.Context.Growth.Rise.Index != 3 {
		t.Fatal(current.Context.Growth, err)
	}
	page, err := db.SessionGrowth(key, latest, 3)
	if err != nil || len(page.Points) != 3 {
		t.Fatal(page, err)
	}
	p := page.Points[2]
	if p.ID != third || p.Change == nil || *p.Change != *current.Context.Growth.Rise || p.Change.Delta != 1+len(extra) ||
		p.Change.Part != "results" || p.Change.PartDelta != len(extra) ||
		p.Input == nil || *p.Input != 3300 || p.Cached == nil || *p.Cached != 1800 {
		t.Fatal(p, p.Change)
	}
	trail, err := db.SessionCarryTrail(key, latest, first)
	if err != nil || trail.Repeats != 2 || trail.RepeatBytes != 2*int64(len(output)) || len(trail.Items) != 1 ||
		trail.Items[0].NextID != second || trail.Items[0].LastID != third {
		t.Fatal(trail, err)
	}
	changed, err := db.SessionCarryTrail(key, latest, third)
	if err != nil || changed.ExistingResults != 1 || changed.NewResults != 1 || changed.Repeats != 0 {
		t.Fatal(changed, err)
	}
	old, err := db.SessionGrowth(key, end.Latest, 2)
	if err != nil || old.Total != 2 || old.Points[1].Change == nil || old.Points[1].Change.Delta != 0 {
		t.Fatal(old, err)
	}
}
